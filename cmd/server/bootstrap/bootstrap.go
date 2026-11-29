// Package bootstrap 组装 oekit 生命周期、日志、指标、数据层与 Hertz 服务。
//
// 对齐生产形态（VersionReleaseManagementService / argus-service）：
//   - bootstrap.New + Run：初始化 → 运行 → 优雅关停
//   - oekit/hertz.RunServer + WithOnReady：探活可建连后置 Ready
//   - mw.DefaultMiddleware：TraceID / Recovery / AccessLog（响应自管）
//   - AddResourceTimeout：单资源独立关停预算
package bootstrap

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/hertz-contrib/cors"
	oekibootstrap "github.com/oekit/bootstrap"
	oekithz "github.com/oekit/hertz"
	"github.com/oekit/hertz/health"
	hzmetrics "github.com/oekit/hertz/metrics"
	"github.com/oekit/hertz/hertzotel"
	"github.com/oekit/logx"
	ekitmetrics "github.com/oekit/metrics"
	mw "github.com/oekit/middleware"
	"github.com/oekit/tracing"

	hertzrouter "{{.module_name}}/gen/http/router"
	"{{.module_name}}/internal/conf"
	"{{.module_name}}/internal/repo/db"
	"{{.module_name}}/internal/repo/redis"
)

// Run 启动服务；失败时打印错误并返回非 nil（main 据此 exit 1）。
func Run() error {
	cfg, err := conf.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		return err
	}

	logger := logx.NewSlogLogger(cfg.App.Name)
	logx.SetDefault(logger)
	// hlog 桥接：Hertz 内建日志汇入 logx
	hlog.SetSilentMode(true)
	hlog.SetLogger(oekithz.NewLogger(logger))

	// 指标统一抓取面：app_build_info / go_* / process_* + 业务计数器
	ekitmetrics.Init(cfg.App.Name)

	// 分布式追踪：必须在一切插桩件构造之前 Init（tracing #170）。
	// TRACING_ENDPOINT 空 = 只装本地 provider 不联网；指标走 /metrics 不走 OTLP。
	traceProv, err := tracing.Init(tracing.Config{
		ServiceName:    cfg.App.Name,
		Endpoint:       cfg.Tracing.Endpoint,
		Protocol:       cfg.Tracing.Protocol,
		Insecure:       cfg.Tracing.Insecure,
		SampleRate:     cfg.Tracing.SampleRate,
		DisableMetrics: true,
	})
	if err != nil {
		logger.Error("tracing init failed", logx.ErrKey, err)
		return err
	}

	b, err := oekibootstrap.New(
		oekibootstrap.WithServiceName(cfg.App.Name),
		oekibootstrap.WithShutdownTimeout(cfg.ShutdownTimeout),
	)
	if err != nil {
		logger.Error("bootstrap new failed", logx.ErrKey, err)
		return err
	}

	return b.Run(func(app *oekibootstrap.App) error {
		app.AddResourceTimeout("tracing", 5*time.Second, func(ctx context.Context) error {
			return traceProv.Shutdown(ctx)
		})

		// --- 数据层 ---
		if err := db.Init(&cfg.Database); err != nil {
			logger.Error("init database failed", logx.ErrKey, err)
			return err
		}
		sqlDB, err := db.GetDB().DB()
		if err != nil {
			logger.Error("get sql.DB failed", logx.ErrKey, err)
			return err
		}
		app.AddResourceTimeout("database", 5*time.Second, func(ctx context.Context) error {
			return sqlDB.Close()
		})

		if cfg.Redis != nil {
			if err := redis.Init(cfg.Redis); err != nil {
				logger.Error("init redis failed", logx.ErrKey, err)
				return err
			}
			rdb := redis.GetClient()
			app.AddResourceTimeout("redis", 5*time.Second, func(ctx context.Context) error {
				return rdb.Close(ctx)
			})
		}

		// --- HTTP ---
		addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
		htrace := hertzotel.NewServerTracing()
		h := server.New(
			server.WithHostPorts(addr),
			server.WithExitWaitTime(cfg.ShutdownTimeout),
			htrace.Option,
		)

		// 标准栈：TraceID → Recovery → AccessLog（DisableResponseWrap：resp 信封自管）
		skip := []string{"/healthz", "/health", "/ping", "/buildVersion", "/metrics", "/ready", "/live"}
		h.Use(htrace.Middleware)
		h.Use(mw.DefaultMiddleware(mw.StackConfig{
			SkipPaths:           skip,
			DisableResponseWrap: true,
		})...)
		h.Use(mw.NewPrometheusMetrics(mw.PrometheusConfig{
			Namespace:   "app_http",
			ServiceName: cfg.App.Name,
			SkipPaths:   []string{"/metrics"},
			Registry:    ekitmetrics.Registry,
		}).Middleware())

		// CORS：oekit middleware 官方边界 = hertz-contrib
		allowOrigins := cfg.CORSAllowOrigins
		if len(allowOrigins) == 0 {
			allowOrigins = []string{"*"}
		}
		h.Use(cors.New(cors.Config{
			AllowOrigins:     allowOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Requested-With"},
			ExposeHeaders:    []string{"Content-Length", "Content-Type"},
			AllowCredentials: false,
			MaxAge:           24 * time.Hour,
		}))

		// IDL 生成路由
		hertzrouter.GeneratedRegister(h)

		// K8s / 运维探针 + 版本端点
		health.RegisterHealthRoutes(h,
			health.WithCheckers(health.NamedDBChecker("database", sqlDB)),
		)

		// Prometheus 抓取面
		h.GET("/metrics", hzmetrics.MetricsHandler())

		// 就绪门：TCP 可建连后置 Ready（接入 NNS / K8s readiness 时生效）
		oekithz.RunServer(app, "hertz", h, oekithz.WithOnReady(func(ctx context.Context) {
			app.Ready()
			logger.Info("server ready", "addr", addr)
		}))

		logger.Info("server starting", "addr", addr)
		<-app.Context().Done()
		logger.Info("server stopped")
		return nil
	})
}

# CloudWeGo 微服务模板（oekit 基线）

基于 **CloudWeGo Hertz + Kitex**，并接入 **oekit** 生产基线的 Go 微服务脚手架。

## 🚀 快速使用

### 方式1：使用 scaffold CLI（推荐）

```bash
go install github.com/your-org/scaffold/cmd/scaffold@latest

scaffold create /opt/project/cloudwego-template \
  --project-name my-service \
  --module-name github.com/myorg/my-service \
  --output /path/to/output
```

### 方式2：手动替换

```bash
cp -r /opt/project/cloudwego-template /path/to/my-service
cd /path/to/my-service

PROJECT_NAME="my-service"
MODULE_NAME="github.com/myorg/my-service"
DESCRIPTION="我的微服务"
AUTHOR="张三"
SERVER_PORT="8888"
DB_NAME="my_service"

find . -type f \( -name "*.go" -o -name "*.yaml" -o -name "*.yml" -o -name "*.md" -o -name "go.mod" -o -name "Dockerfile" -o -name "Makefile" \) \
  -not -path "./.git/*" -exec sed -i '' \
  -e "s|{{.project_name}}|${PROJECT_NAME}|g" \
  -e "s|{{.module_name}}|${MODULE_NAME}|g" \
  -e "s|{{.description}}|${DESCRIPTION}|g" \
  -e "s|{{.author}}|${AUTHOR}|g" \
  -e "s|{{.server_port}}|${SERVER_PORT}|g" \
  -e "s|{{.db_name}}|${DB_NAME}|g" \
  {} +

go mod tidy
make tools-install
make gen-update-all
make run
```

## 📋 模板变量

| 变量名 | 说明 | 默认值 | 必填 |
|--------|------|--------|------|
| `project_name` | 项目名称 | `my-service` | ✅ |
| `module_name` | Go Module 名称 | `github.com/example/my-service` | ✅ |
| `description` | 项目描述 | `A Hertz microservice with oekit` | ❌ |
| `author` | 作者名称 | `张三` | ❌ |
| `server_port` | 服务端口 | `8888` | ❌ |
| `db_driver` | 数据库类型 | `sqlite` | ❌ |
| `db_name` | 数据库名称 | `my_service` | ❌ |
| `enable_redis` | 启用 Redis | `false` | ❌ |

## 🎯 项目特性（v1.4）

- ✅ **Hz IDL 驱动**: Proto 定义 HTTP API
- ✅ **Kitex RPC**: Protobuf RPC 生成位
- ✅ **oekit 生命周期**: bootstrap Run + Ready + 资源关停预算
- ✅ **oekit 中间件栈**: TraceID / Recovery / AccessLog / 指标
- ✅ **logx 日志**: 结构化 kv + trace_id
- ✅ **core/config**: env 优先 + YAML 底
- ✅ **BizError + mw.Fail**: 统一业务错误出口
- ✅ **可观测**: Prometheus `/metrics` + 健康探针 + 可选 OTLP tracing
- ✅ **多数据库**: SQLite / MySQL / PostgreSQL（gormx）
- ✅ **Redis**: redisx（默认关闭）
- ✅ **oagentkit 文档**: Agent 能力按需叠加说明

## 📁 项目结构

```
{{.project_name}}/
├── cmd/server/          # 入口 + oekit bootstrap 装配
├── configs/             # YAML 配置底（env 可覆盖）
├── gen/http|rpc/        # hz / kitex 生成物
├── idl/                 # 接口定义
├── internal/
│   ├── app/             # 业务逻辑
│   ├── conf/            # core/config 加载
│   ├── pkg/             # errors(BizError) / logger(logx) / resp
│   ├── repo/            # db(gormx) / redis(redisx)
│   └── transport/       # 业务 HTTP 层
├── docs/
│   ├── OEKIT_OAGENTKIT.md  # oekit/oagentkit 接入说明
│   └── ...
├── scripts/
├── scaffold.yaml
├── Makefile             # 含 oekit-get / oagentkit-get
└── go.mod               # Go 1.26 + oekit 矩阵
```

## 🔧 首次运行

```bash
# 1. 工具
make tools-install

# 2. 依赖（模板已含 oekit；升级用）
go mod tidy
# make oekit-get

# 3. 生成代码
make gen-update-all

# 4. 运行（env 或 configs/config.yaml）
APP_NAME={{.project_name}} SERVER_PORT={{.server_port}} make run

# 探针
curl localhost:{{.server_port}}/ping
curl localhost:{{.server_port}}/health
curl localhost:{{.server_port}}/metrics
```

## 🤖 oagentkit（可选）

纯微服务无需 oagentkit。需要 Agent 能力时按模块叠加，**不要** require 已退役的
`github.com/oagentkit/agentkit` 门面：

```bash
make oagentkit-get MODULES="github.com/oagentkit/llm github.com/oagentkit/rag"
```

完整能力表与分层图见 [docs/OEKIT_OAGENTKIT.md](docs/OEKIT_OAGENTKIT.md)。

## 📚 文档

- [docs/OEKIT_OAGENTKIT.md](docs/OEKIT_OAGENTKIT.md) — **oekit / oagentkit 接入与演进总结**
- [README.md](README.md) — 完整项目文档
- [docs/CHANGELOG.md](docs/CHANGELOG.md) — 版本变更
- [TEMPLATE_README.md](TEMPLATE_README.md) — 模板使用说明

## 📄 License

MIT

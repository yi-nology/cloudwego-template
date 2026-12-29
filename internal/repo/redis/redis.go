// Package redis 封装 oekit/redisx 客户端（Close(ctx) 由 bootstrap 托管）。
package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/oekit/logx"
	"github.com/oekit/redisx"
	"{{.module_name}}/internal/conf"
)

var client *redisx.Client

// Init 连接并 Ping；失败返回 error（fail-fast）。
func Init(cfg *conf.RedisConfig) error {
	c, err := redisx.NewClientFromAddr(cfg.Addr(), cfg.Password, cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close(context.Background())
		return fmt.Errorf("failed to ping redis: %w", err)
	}
	client = c
	logx.Info("redis connected", "addr", cfg.Addr())
	return nil
}

// GetClient 返回 *redisx.Client；未初始化时为 nil。
func GetClient() *redisx.Client {
	return client
}

// Close 关闭连接（bootstrap 已托管；保留给测试）。
func Close(ctx context.Context) error {
	if client != nil {
		return client.Close(ctx)
	}
	return nil
}

// ErrNotInitialized 表示 Redis 未初始化（默认配置 enable_redis=false，bootstrap 不会调用 Init）。
var ErrNotInitialized = errors.New("redis: client not initialized")

// --- 常用便捷方法（委托 redisx；原生 go-redis 走 GetClient().Client()）---
// 未初始化（client == nil）时统一返回 ErrNotInitialized，不会 nil 解引用 panic。

func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	if client == nil {
		return ErrNotInitialized
	}
	return client.Set(ctx, key, value, expiration).Err()
}

func Get(ctx context.Context, key string) (string, error) {
	if client == nil {
		return "", ErrNotInitialized
	}
	return client.Get(ctx, key).Result()
}

func Del(ctx context.Context, keys ...string) error {
	if client == nil {
		return ErrNotInitialized
	}
	return client.Del(ctx, keys...).Err()
}

func Exists(ctx context.Context, keys ...string) (int64, error) {
	if client == nil {
		return 0, ErrNotInitialized
	}
	return client.Exists(ctx, keys...).Result()
}

func Expire(ctx context.Context, key string, expiration time.Duration) error {
	if client == nil {
		return ErrNotInitialized
	}
	return client.Expire(ctx, key, expiration).Err()
}

func TTL(ctx context.Context, key string) (time.Duration, error) {
	if client == nil {
		return 0, ErrNotInitialized
	}
	return client.Client().TTL(ctx, key).Result()
}

func Incr(ctx context.Context, key string) (int64, error) {
	if client == nil {
		return 0, ErrNotInitialized
	}
	return client.Incr(ctx, key).Result()
}

func Decr(ctx context.Context, key string) (int64, error) {
	if client == nil {
		return 0, ErrNotInitialized
	}
	return client.Decr(ctx, key).Result()
}

func HSet(ctx context.Context, key string, values ...interface{}) error {
	if client == nil {
		return ErrNotInitialized
	}
	return client.HSet(ctx, key, values...).Err()
}

func HGet(ctx context.Context, key, field string) (string, error) {
	if client == nil {
		return "", ErrNotInitialized
	}
	return client.HGet(ctx, key, field).Result()
}

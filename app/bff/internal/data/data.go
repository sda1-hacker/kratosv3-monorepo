package data

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	iamv1 "kratosv3-monorepo/api/iam/v1"
	todov1 "kratosv3-monorepo/api/todo/v1"
	"kratosv3-monorepo/app/bff/internal/conf"
	pkgreg "kratosv3-monorepo/pkg/registry"

	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// ProviderSet 提供 BFF 外部依赖（Nacos 服务发现 + 下游 gRPC 客户端 + 真实就绪探针）
// 数据源来自于外部的 gRPC 微服务，按 Kratos 整洁架构归属 data 层
var ProviderSet = wire.NewSet(NewDiscovery, NewIamClient, NewTodoClient, NewReadyChecker)

// ReadyChecker K8s 就绪探针函数（/readyz 调用，实时检查上游 IAM 可用实例与可选 Redis 状态）
type ReadyChecker func(context.Context) error

// NewDiscovery 初始化 Nacos 服务发现客户端
func NewDiscovery(c *conf.Registry, logger *slog.Logger) (kregistry.Discovery, func(), error) {
	nc := c.GetNacos()
	return pkgreg.NewNacosDiscovery(pkgreg.NacosConfig{
		Addr:        nc.GetAddr(),
		Port:        nc.GetPort(),
		NamespaceID: nc.GetNamespaceId(),
		Group:       nc.GetGroup(),
		TimeoutMs:   nc.GetTimeoutMs(),
		LogDir:      nc.GetLogDir(),
		CacheDir:    nc.GetCacheDir(),
		LogLevel:    nc.GetLogLevel(),
	}, logger)
}

// NewIamClient 通过 Nacos 服务发现 + P2C 负载均衡创建 IAM gRPC 客户端
func NewIamClient(c *conf.Clients, d kregistry.Discovery, logger *slog.Logger) (iamv1.IamServiceClient, func(), error) {
	iamCfg := c.GetIam()
	serviceName := iamCfg.GetServiceName()
	if serviceName == "" {
		serviceName = "app.iam"
	}
	conn, cleanup, err := pkgreg.DialGRPC(
		context.Background(),
		serviceName,
		iamCfg.GetTimeout().AsDuration(),
		d,
		logger,
	)
	if err != nil {
		return nil, nil, err
	}
	return iamv1.NewIamServiceClient(conn), cleanup, nil
}

// NewTodoClient 通过 Nacos 服务发现 + P2C 负载均衡创建 Todo 模板服务 gRPC 客户端
// （后续接入新微服务如 inventory 时，直接复制本方法替换 serviceName 与 proto 客户端即可）
func NewTodoClient(c *conf.Clients, d kregistry.Discovery, logger *slog.Logger) (todov1.TodoServiceClient, func(), error) {
	todoCfg := c.GetTodo()
	serviceName := todoCfg.GetServiceName()
	if serviceName == "" {
		serviceName = "app.todo"
	}
	conn, cleanup, err := pkgreg.DialGRPC(
		context.Background(),
		serviceName,
		todoCfg.GetTimeout().AsDuration(),
		d,
		logger,
	)
	if err != nil {
		return nil, nil, err
	}
	return todov1.NewTodoServiceClient(conn), cleanup, nil
}

// NewReadyChecker 构造 BFF /readyz 真实就绪检测：确认 Nacos 中存在健康的 IAM 实例（且若启用了 Redis 则探测连通性）
func NewReadyChecker(c *conf.Clients, d kregistry.Discovery, rdb *redis.Client) ReadyChecker {
	serviceName := c.GetIam().GetServiceName()
	if serviceName == "" {
		serviceName = "app.iam"
	}
	targetName := pkgreg.GRPCServiceName(serviceName)
	return func(ctx context.Context) error {
		instances, err := d.GetService(ctx, targetName)
		if err != nil {
			return fmt.Errorf("nacos discovery %s failed: %w", targetName, err)
		}
		if len(instances) == 0 {
			return fmt.Errorf("no healthy instances registered for %s", targetName)
		}
		if rdb != nil {
			if err := rdb.Ping(ctx).Err(); err != nil {
				return fmt.Errorf("redis not ready: %w", err)
			}
		}
		return nil
	}
}

// NewOptionalRedisClient 初始化 BFF 可选的 Redis 客户端（用于集群分布式限流）：
// 1. 当 data.redis.enabled=false 时返回 nil，限流器自动只使用单机模式
// 2. 当启动时 Redis 暂时不可达，仅打印 Warn 日志并返回 nil，避免阻塞网关启动（运行期平滑降级为单机限流）
func NewOptionalRedisClient(c *conf.Data, logger *slog.Logger) (*redis.Client, func()) {
	noop := func() {}
	rc := c.GetRedis()
	if rc == nil || !rc.GetEnabled() || rc.GetAddr() == "" {
		logger.Info("bff redis disabled, distributed rate limit will use local token bucket")
		return nil, noop
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         rc.GetAddr(),
		Password:     rc.GetPassword(),
		DB:           int(rc.GetDb()),
		ReadTimeout:  rc.GetReadTimeout().AsDuration(),
		WriteTimeout: rc.GetWriteTimeout().AsDuration(),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		logger.Warn("bff redis ping failed on startup, degrading distributed rate limit to local mode",
			slog.String("addr", rc.GetAddr()),
			slog.Any("err", err),
		)
		return nil, noop
	}

	logger.Info("bff redis connected for distributed rate limiting", slog.String("addr", rc.GetAddr()))
	cleanup := func() {
		if err := rdb.Close(); err != nil {
			logger.Error("failed closing bff redis", slog.Any("err", err))
		}
	}
	return rdb, cleanup
}

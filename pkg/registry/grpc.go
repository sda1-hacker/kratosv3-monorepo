package registry

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"kratosv3-monorepo/pkg/otelx"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/circuitbreaker"
	mdmw "github.com/go-kratos/kratos/v3/middleware/metadata"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	kgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	stdgrpc "google.golang.org/grpc"
)

// GRPCServiceName 适配 Kratos 官方 contrib/registry/nacos/v3 的服务名约定：
// Nacos Register() 会自动将服务注册为 "<name>.<scheme>"（如 "app.iam.grpc"），
// 但 Watch/GetService 不会自动补后缀。因此统一在此处幂等补齐 ".grpc"，配置里写 "app.iam" 或 "app.iam.grpc" 均可工作。
func GRPCServiceName(serviceName string) string {
	serviceName = strings.TrimSpace(serviceName)
	if serviceName == "" || strings.HasSuffix(serviceName, ".grpc") {
		return serviceName
	}
	return serviceName + ".grpc"
}

// DialGRPC 统一的基于服务发现的 gRPC 客户端拨号器
// timeout 可由各服务配置文件指定（<=0 时默认 2s）
func DialGRPC(
	ctx context.Context,
	serviceName string,
	timeout time.Duration,
	discovery kregistry.Discovery,
	logger *slog.Logger,
	extraMws ...middleware.Middleware,
) (*stdgrpc.ClientConn, func(), error) {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	targetName := GRPCServiceName(serviceName)
	mws := append([]middleware.Middleware{
		recovery.Recovery(),
		tracing.Client(),
		otelx.ClientMetricsMiddleware("app.grpc.client"),
		circuitbreaker.Client(),
		mdmw.Client(),
	}, extraMws...)

	conn, err := kgrpc.NewClient(
		ctx,
		kgrpc.WithEndpoint("discovery:///"+targetName),
		kgrpc.WithDiscovery(discovery),
		kgrpc.WithTimeout(timeout),
		kgrpc.WithMiddleware(mws...),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("dial grpc service %s failed: %w", targetName, err)
	}
	cleanup := func() {
		logger.Info("closing grpc client conn", slog.String("target", targetName))
		_ = conn.Close()
	}
	return conn, cleanup, nil
}

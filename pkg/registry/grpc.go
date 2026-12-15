package registry

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware/circuitbreaker"
	"kratosv3-monorepo/pkg/otelx"
	"log/slog"
	"time"

	"github.com/go-kratos/kratos/v3/middleware"
	mdmw "github.com/go-kratos/kratos/v3/middleware/metadata"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	kgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	stdgrpc "google.golang.org/grpc"
)

// DialGRPC 统一的基于服务发现的 gRPC 客户端拨号器
func DialGRPC(
	ctx context.Context,
	serviceName string,
	discovery kregistry.Discovery,
	logger *slog.Logger,
	extraMws ...middleware.Middleware,
) (*stdgrpc.ClientConn, func(), error) {
	mws := append([]middleware.Middleware{
		recovery.Recovery(),
		tracing.Client(), // 自动创建 Client Span 并把 TraceID 写进 gRPC Header！
		otelx.ClientMetricsMiddleware("wms.grpc.client"), //  自动统计客户端 RPC 耗时和错误率
		circuitbreaker.Client(),                          // 全仓所有 gRPC 客户端自动拥有 Google SRE 按 Operation 粒度熔断！
		mdmw.Client(),                                    // 自动把 x-md-global-* 透传给下游 gRPC 微服务
	}, extraMws...)

	conn, err := kgrpc.NewClient(
		ctx,
		kgrpc.WithEndpoint("discovery:///"+serviceName),
		kgrpc.WithDiscovery(discovery),
		kgrpc.WithTimeout(2*time.Second), // RPC 超时 2s < BFF HTTP 超时 3s
		kgrpc.WithMiddleware(mws...),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("dial grpc service %s failed: %w", serviceName, err)
	}
	cleanup := func() {
		logger.Info("closing grpc client conn", slog.String("target", serviceName))
		_ = conn.Close()
	}
	return conn, cleanup, nil
}

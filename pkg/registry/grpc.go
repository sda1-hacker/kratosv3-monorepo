package registry

import (
	"context"
	"fmt"
	"log/slog"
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
	mws := append([]middleware.Middleware{
		recovery.Recovery(),
		tracing.Client(),
		otelx.ClientMetricsMiddleware("wms.grpc.client"),
		circuitbreaker.Client(),
		mdmw.Client(),
	}, extraMws...)

	conn, err := kgrpc.NewClient(
		ctx,
		kgrpc.WithEndpoint("discovery:///"+serviceName),
		kgrpc.WithDiscovery(discovery),
		kgrpc.WithTimeout(timeout),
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

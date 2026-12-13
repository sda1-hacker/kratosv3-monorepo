package registry

import (
	"context"
	"fmt"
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
		mdmw.Client(), // 自动把 x-md-global-* 透传给下游 gRPC 微服务
	}, extraMws...)

	conn, err := kgrpc.NewClient(
		ctx,
		kgrpc.WithEndpoint("discovery:///"+serviceName),
		kgrpc.WithDiscovery(discovery),
		kgrpc.WithTimeout(3*time.Second),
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

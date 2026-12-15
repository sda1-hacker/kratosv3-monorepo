package server

import (
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/app/iam/internal/service"

	mdmw "github.com/go-kratos/kratos/v3/middleware/metadata"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
)

func NewGRPCServer(c *conf.Server, iam *service.IamService) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			ratelimit.Server(), //  Kratos v3 内置 BBR 自适应过载保护！
			mdmw.Server(),      // 自动接收上游 BFF 透传过来的 x-md-global-* 身份信息！
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	iamv1.RegisterIamServiceServer(srv, iam)
	return srv
}

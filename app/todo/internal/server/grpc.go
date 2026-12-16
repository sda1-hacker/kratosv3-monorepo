package server

import (
	"log/slog"

	todov1 "kratosv3-monorepo/api/todo/v1"
	"kratosv3-monorepo/app/todo/internal/conf"
	"kratosv3-monorepo/app/todo/internal/service"
	pkgmw "kratosv3-monorepo/pkg/middleware"
	"kratosv3-monorepo/pkg/otelx"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	mdmw "github.com/go-kratos/kratos/v3/middleware/metadata"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
)

func NewGRPCServer(appConf *conf.App, c *conf.Server, todoSvc *service.TodoService, logger *slog.Logger) *grpc.Server {
	appName := appConf.GetName()
	if appName == "" {
		appName = "app.todo"
	}
	opts := []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),                       // 自动续接 BFF 传来的 W3C TraceID
			otelx.ServerMetricsMiddleware(appName), // 统计 gRPC QPS / 状态码 / 延迟
			ratelimit.Server(),                     // Kratos v3 内置 BBR 自适应过载保护
			mdmw.Server(),                          // 自动接收上游 BFF 透传的 x-md-global-* 身份与通用数据权限
			pkgmw.AccessLogMiddleware(logger),      // 结构化脱敏访问日志（自动带 trace_id）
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
	todov1.RegisterTodoServiceServer(srv, todoSvc)
	return srv
}

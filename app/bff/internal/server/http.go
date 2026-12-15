package server

import (
	"context"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	middleware2 "kratosv3-monorepo/pkg/middleware"
	"kratosv3-monorepo/pkg/otelx"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/app/bff/internal/service"
	"kratosv3-monorepo/pkg/auth"

	kjwt "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/http"
	golangjwt "github.com/golang-jwt/jwt/v5"
)

// newWhiteListMatcher 白名单：注册、登录、刷新 Token 跳过 JWT 与 RBAC（返回 false 放行）
func newWhiteListMatcher() selector.MatchFunc {
	whiteList := map[string]struct{}{
		bffv1.OperationAuthServiceRegister:     {},
		bffv1.OperationAuthServiceLogin:        {},
		bffv1.OperationAuthServiceRefreshToken: {},
	}
	return func(ctx context.Context, operation string) bool {
		if _, ok := whiteList[operation]; ok {
			return false
		}
		return true
	}
}

// dynamicSwitchMiddleware 根据 Nacos 热更新配置实时控制维护模式与注册开关
func dynamicSwitchMiddleware(dyn *conf.DynamicHolder) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			cfg := dyn.Get()

			// 1. 维护模式：拦截全站请求，返回 503
			if cfg.MaintenanceMode {
				msg := cfg.MaintenanceMessage
				if msg == "" {
					msg = "系统维护中"
				}
				return nil, kerrors.ServiceUnavailable("MAINTENANCE_MODE", msg)
			}

			// 2. 注册开关：精准拦截注册接口，返回 403
			if !cfg.AllowRegister {
				if tr, ok := transport.FromServerContext(ctx); ok && tr.Operation() == bffv1.OperationAuthServiceRegister {
					return nil, kerrors.Forbidden("REGISTER_DISABLED", "当前暂停新用户注册")
				}
			}

			return handler(ctx, req)
		}
	}
}

// dynamicAuthMiddleware 在 JWT 验签通过后执行：
// 1. 确认必须是 access token（拒绝拿 refresh token 直接调业务接口）
// 2. gRPC 调用 app/iam CheckAuth（走 Redis 核对 token_version 秒踢 + 动态 RBAC 权限）
// 3. 通过后调用 auth.WithOperator，把操作员身份写入 ctx 与 Kratos Global Metadata 透传给下游！
func dynamicAuthMiddleware(iamClient iamv1.IamServiceClient) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			claims, ok := auth.FromJWTContext(ctx)
			if !ok || claims.TokenType != auth.TokenTypeAccess {
				return nil, kerrors.Unauthorized("INVALID_TOKEN", "无效的访问令牌")
			}

			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, kerrors.Unauthorized("UNAUTHORIZED", "无法获取请求上下文")
			}

			// 远程调用 iam 微服务做秒踢检查 + 动态权限检查
			reply, err := iamClient.CheckAuth(ctx, &iamv1.CheckAuthRequest{
				UserId:       claims.UserID,
				TokenVersion: claims.TokenVersion,
				Operation:    tr.Operation(),
			})
			if err != nil {
				return nil, err
			}
			if !reply.GetAllowed() {
				if reply.GetDenyReason() == "TOKEN_REVOKED" {
					return nil, kerrors.Unauthorized("TOKEN_REVOKED", "登录已失效，请重新登录")
				}
				return nil, kerrors.Forbidden("PERMISSION_DENIED", "权限不足，无法访问该接口")
			}

			// 鉴权通过！注入操作员身份（自动通过 x-md-global-* 透传给后续所有 gRPC 微服务）
			ctx = auth.WithOperator(ctx, &auth.Operator{
				UserID:   claims.UserID,
				Username: claims.Username,
				Roles:    reply.GetRoles(),
			})
			return handler(ctx, req)
		}
	}
}

func NewHTTPServer(
	c *conf.Server,
	authConf *conf.Auth,
	dyn *conf.DynamicHolder,
	iamClient iamv1.IamServiceClient,
	authSvc *service.AuthService,
) *http.Server {
	jwtMiddleware := kjwt.Server(
		func(token *golangjwt.Token) (any, error) {
			return []byte(authConf.GetJwtSecret()), nil
		},
		kjwt.WithSigningMethod(golangjwt.SigningMethodHS256),
		kjwt.WithClaims(func() golangjwt.Claims {
			return &auth.CustomClaims{}
		}),
	)

	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),                         // 入口生成/接收 TraceID
			otelx.ServerMetricsMiddleware("wms.bff"), //  统计 HTTP QPS / 状态码 / 延迟直方图
			// 1. 全站 BBR 自适应过载保护（防整机 CPU 打满崩溃）
			ratelimit.Server(),
			// 2. 登录 & 注册敏感接口精确限流：每秒 2 次、突发最多 3 次（防暴力破解 + 方便本地实测 429！）
			// 后期可以对其他的接口进行精准限流，这里仅做测试
			selector.Server(
				ratelimit.Server(ratelimit.WithLimiter(middleware2.NewTokenBucketLimiter(2, 3))),
			).Path(
				bffv1.OperationAuthServiceLogin,
				bffv1.OperationAuthServiceRegister,
			).Build(),

			// nacos 动态配置
			dynamicSwitchMiddleware(dyn),

			// jwt，鉴权
			selector.Server(
				jwtMiddleware,
				dynamicAuthMiddleware(iamClient),
			).Match(newWhiteListMatcher()).Build(),
		),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := http.NewServer(opts...)
	bffv1.RegisterAuthServiceHTTPServer(srv, authSvc)
	srv.Handle("/metrics", promhttp.Handler()) // 暴露 Prometheus /metrics 端点
	return srv
}

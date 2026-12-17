package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	stdhttp "net/http"
	"strconv"
	"strings"
	"time"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/app/bff/internal/data"
	"kratosv3-monorepo/app/bff/internal/service"
	"kratosv3-monorepo/pkg/auth"
	pkgmw "kratosv3-monorepo/pkg/middleware"
	"kratosv3-monorepo/pkg/otelx"

	kjwt "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	golangjwt "github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// newWhiteListMatcher 白名单：获取验证码、注册、登录、刷新 Token 跳过 JWT 与 RBAC（返回 false 放行）
func newWhiteListMatcher() selector.MatchFunc {
	whiteList := map[string]struct{}{
		bffv1.OperationAuthServiceGetCaptcha:   {},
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
// 2. gRPC 调用 app/iam CheckAuth（走 Redis 核对 token_version 秒踢 + 动态 API RBAC + 通用数据权限）
// 3. 通过后调用 auth.WithOperator，把操作员身份与数据权限写入 ctx 与 Kratos Global Metadata 透传给下游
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

			// JWT 已验签通过，先将基础身份写入外层日志/审计槽位，确保后续 403/401 拒绝也能准确追溯操作人
			auth.RecordOperatorInSlot(ctx, &auth.Operator{
				UserID:   claims.UserID,
				Username: claims.Username,
			})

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

			ctx = auth.WithOperator(ctx, &auth.Operator{
				UserID:    claims.UserID,
				Username:  claims.Username,
				Roles:     reply.GetRoles(),
				DeptID:    reply.GetDeptId(),
				DataScope: reply.GetDataScope(),
				ScopeIDs:  reply.GetScopeIds(),
			})
			return handler(ctx, req)
		}
	}
}

// auditLogMiddleware 异步操作审计中间件（对标 gin-vue-admin OperationRecord）：
// 自动记录所有写操作（POST/PUT/PATCH/DELETE）的操作人、接口、状态码、耗时与 OTel TraceID，
// 通过有界信号量 + 独立超时上下文异步上报给 IAM 服务，绝不阻塞主业务链路。
func auditLogMiddleware(iamClient iamv1.IamServiceClient, trustProxy bool, logger *slog.Logger) middleware.Middleware {
	sem := make(chan struct{}, 128) // 并发上限保护，防止异常洪峰导致 goroutine 膨胀
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			start := time.Now()
			reply, err := handler(ctx, req)

			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return reply, err
			}
			htr, ok := tr.(khttp.Transporter)
			if !ok || htr.Request() == nil {
				return reply, err
			}
			httpReq := htr.Request()
			// 只审计写操作，避免高频 GET 查询写爆日志表
			if httpReq.Method == stdhttp.MethodGet || httpReq.Method == stdhttp.MethodHead || httpReq.Method == stdhttp.MethodOptions {
				return reply, err
			}

			var (
				operatorID int64
				username   string
			)
			if op, ok := auth.OperatorFromContext(ctx); ok {
				operatorID = op.UserID
				username = op.Username
			} else if loginReq, ok := req.(*iamv1.LoginRequest); ok {
				username = loginReq.GetUsername()
			} else if regReq, ok := req.(*iamv1.RegisterRequest); ok {
				username = regReq.GetUsername()
			}

			var (
				statusCode int32 = stdhttp.StatusOK
				errMsg     string
			)
			if err != nil {
				se := kerrors.FromError(err)
				statusCode = se.Code
				errMsg = se.Message
			}

			record := &iamv1.CreateOperationLogRequest{
				OperatorId:   operatorID,
				Username:     username,
				Operation:    tr.Operation(),
				Method:       httpReq.Method,
				Path:         httpReq.URL.Path,
				ClientIp:     extractClientIP(httpReq, trustProxy),
				StatusCode:   statusCode,
				LatencyMs:    time.Since(start).Milliseconds(),
				ErrorMessage: errMsg,
				TraceId:      tracing.TraceID(ctx),
			}

			select {
			case sem <- struct{}{}:
				go func() {
					defer func() { <-sem }()
					auditCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					if _, writeErr := iamClient.CreateOperationLog(auditCtx, record); writeErr != nil {
						logger.Warn("async write operation audit log failed", slog.Any("err", writeErr), slog.String("operation", record.Operation))
					}
				}()
			default:
				logger.Warn("operation audit log buffer full, dropping record", slog.String("operation", record.Operation))
			}

			return reply, err
		}
	}
}

func makeClientIPExtractor(trustProxy bool) func(context.Context) string {
	return func(ctx context.Context) string {
		tr, ok := transport.FromServerContext(ctx)
		if !ok {
			return ""
		}
		htr, ok := tr.(khttp.Transporter)
		if !ok || htr.Request() == nil {
			return ""
		}
		return extractClientIP(htr.Request(), trustProxy)
	}
}

func extractUserIDFromContext(ctx context.Context) (string, bool) {
	op, ok := auth.OperatorFromContext(ctx)
	if !ok || op.UserID <= 0 {
		return "", false
	}
	return strconv.FormatInt(op.UserID, 10), true
}

// operatorSlotMiddleware 在最外层挂载每请求独立的操作员槽位，
// 使位于鉴权中间件之前的 AccessLogMiddleware 和 auditLogMiddleware 均能读取到鉴权解析出的操作员身份。
func operatorSlotMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			return handler(auth.WithOperatorSlot(ctx), req)
		}
	}
}

// extractClientIP 按 server.http.trust_proxy 配置安全提取客户端 IP：
// - trustProxy == false（默认）：直接取 TCP RemoteAddr，彻底防止恶意客户端伪造代理头绕过限流
// - trustProxy == true（前置 Nginx/Ingress 且会覆写代理头时）：优先取由边缘代理覆写的 X-Real-IP，
//   其次取 X-Forwarded-For 最右侧由可信代理追加的真实对端 IP（防止客户端伪造最左侧条目绕过限流）
func extractClientIP(r *stdhttp.Request, trustProxy bool) string {
	if trustProxy {
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				if ip := strings.TrimSpace(parts[i]); ip != "" {
					return ip
				}
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func NewHTTPServer(
	appConf *conf.App,
	c *conf.Server,
	authConf *conf.Auth,
	dyn *conf.DynamicHolder,
	rateLimiter *pkgmw.RateLimitManager,
	iamClient iamv1.IamServiceClient,
	readyCheck data.ReadyChecker,
	authSvc *service.AuthService,
	todoSvc *service.TodoService,
	logger *slog.Logger,
) *khttp.Server {
	appName := appConf.GetName()
	if appName == "" {
		appName = "app.bff"
	}
	jwtMiddleware := kjwt.Server(
		func(token *golangjwt.Token) (any, error) {
			return []byte(authConf.GetJwtSecret()), nil
		},
		kjwt.WithSigningMethod(golangjwt.SigningMethodHS256),
		kjwt.WithClaims(func() golangjwt.Claims {
			return &auth.CustomClaims{}
		}),
	)

	trustProxy := c.GetHttp().GetTrustProxy()
	corsCfg := c.GetCors()
	opts := []khttp.ServerOption{
		khttp.Filter(pkgmw.CORSFilter(pkgmw.CORSOptions{
			Enabled:      corsCfg.GetEnabled(),
			AllowOrigins: corsCfg.GetAllowOrigins(),
			AllowMethods: corsCfg.GetAllowMethods(),
			AllowHeaders: corsCfg.GetAllowHeaders(),
		})),
		khttp.Middleware(
			recovery.Recovery(),
			tracing.Server(),                         // 入口生成/接收 TraceID
			pkgmw.TraceIDHeaderMiddleware(),        // 将 TraceID 写入响应头 X-Trace-Id（成功与错误响应均携带）
			otelx.ServerMetricsMiddleware(appName), // 统计 HTTP QPS / 状态码 / 延迟直方图
			operatorSlotMiddleware(),               // 挂载操作员槽位，确保外层日志与审计均可读到鉴权结果
			pkgmw.AccessLogMiddleware(logger),      // 密码安全的结构化 HTTP 访问日志（随 Nacos log_level 热切换）
			// 写操作异步审计日志（置于鉴权与限流之外，确保 401/403/429 越权与爆破写请求同样落审计表）
			auditLogMiddleware(iamClient, trustProxy, logger),
			// 1. 全站 BBR 自适应过载保护（防整机 CPU 打满崩溃）
			ratelimit.Server(),
			// 2. 鉴权前动态路由限流：执行 Nacos 中所有 scope="global" 与 scope="ip" 规则（支持 local/redis 双模式热切换）
			rateLimiter.PreAuthMiddleware(makeClientIPExtractor(trustProxy)),
			// 3. Nacos 动态业务开关（维护模式 / 注册开关）
			dynamicSwitchMiddleware(dyn),
			// 4. JWT 验签 + IAM 远程秒踢/动态 RBAC 鉴权 + 元数据透传
			selector.Server(
				jwtMiddleware,
				dynamicAuthMiddleware(iamClient),
			).Match(newWhiteListMatcher()).Build(),
			// 5. 鉴权后动态路由限流：执行 Nacos 中所有 scope="user" 规则（按操作员 user_id 隔离配额）
			rateLimiter.PostAuthMiddleware(extractUserIDFromContext),
		),
	}

	if c.Http.Network != "" {
		opts = append(opts, khttp.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, khttp.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, khttp.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := khttp.NewServer(opts...)
	bffv1.RegisterAuthServiceHTTPServer(srv, authSvc)
	bffv1.RegisterTodoServiceHTTPServer(srv, todoSvc)
	srv.Handle("/metrics", promhttp.Handler())
	// K8s 存活探针（Liveness）：仅确认进程存活
	srv.HandleFunc("/healthz", func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": appName,
		})
	})
	// K8s 就绪探针（Readiness）：真实探测 Nacos 中上游 IAM 实例及可选 Redis 连通性
	srv.HandleFunc("/readyz", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Content-Type", "application/json")
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if readyCheck != nil {
			if err := readyCheck(ctx); err != nil {
				w.WriteHeader(stdhttp.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"status":  "not_ready",
					"service": appName,
					"error":   err.Error(),
				})
				return
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ready",
			"service": appName,
		})
	})
	return srv
}

package middleware

import (
	"context"
	"log/slog"
	"time"

	"kratosv3-monorepo/pkg/auth"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
)

const (
	// HeaderTraceID 统一对外回传链路追踪 ID 的响应头名称
	HeaderTraceID = "X-Trace-Id"
)

// TraceIDHeaderMiddleware 将当前 OpenTelemetry TraceID 写入响应头（X-Trace-Id）：
// 无论接口成功还是返回 401/403/429/500，前端和排查人员都能直接从响应头拿到 TraceID 直达 Jaeger 与审计日志。
func TraceIDHeaderMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				if tid := tracing.TraceID(ctx); tid != "" {
					tr.ReplyHeader().Set(HeaderTraceID, tid)
				}
			}
			return handler(ctx, req)
		}
	}
}

// AccessLogMiddleware 统一结构化请求访问日志中间件（同时适用于 BFF HTTP 与下游 gRPC 微服务）：
// 1. 仅记录元数据（协议、Operation、操作员、状态码、错误原因、耗时），绝不打印原始请求体，从根源杜绝明文密码/Token 泄露
// 2. 自动配合 pkg/logx 提取 trace_id / span_id，且随 Nacos log_level 热更新即时切换输出粒度
// 3. 5xx 记录 Error、4xx 记录 Warn、2xx 记录 Info
func AccessLogMiddleware(logger *slog.Logger) middleware.Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			start := time.Now()
			reply, err := handler(ctx, req)
			latencyMs := time.Since(start).Milliseconds()

			var (
				kind      string
				operation string
			)
			if tr, ok := transport.FromServerContext(ctx); ok {
				kind = tr.Kind().String()
				operation = tr.Operation()
			}

			var (
				code   int32 = 200
				reason string
				errMsg string
			)
			if err != nil {
				se := kerrors.FromError(err)
				code = se.Code
				reason = se.Reason
				errMsg = se.Message
			}

			attrs := []any{
				slog.String("kind", kind),
				slog.String("operation", operation),
				slog.Int("code", int(code)),
				slog.Int64("latency_ms", latencyMs),
			}
			if op, ok := auth.OperatorFromContext(ctx); ok {
				attrs = append(attrs,
					slog.Int64("operator_id", op.UserID),
					slog.String("operator", op.Username),
				)
			}
			if reason != "" {
				attrs = append(attrs, slog.String("reason", reason))
			}
			if errMsg != "" {
				attrs = append(attrs, slog.String("error", errMsg))
			}

			switch {
			case code >= 500:
				logger.ErrorContext(ctx, "rpc request failed", attrs...)
			case code >= 400:
				logger.WarnContext(ctx, "rpc request rejected", attrs...)
			default:
				logger.InfoContext(ctx, "rpc request completed", attrs...)
			}
			return reply, err
		}
	}
}

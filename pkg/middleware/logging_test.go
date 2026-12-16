package middleware

import (
	"bytes"
	"context"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	"go.opentelemetry.io/otel/trace"
)

type headerMap map[string]string

func (h headerMap) Get(key string) string      { return h[key] }
func (h headerMap) Set(key, value string)      { h[key] = value }
func (h headerMap) Add(key, value string)      { h[key] = value }
func (h headerMap) Keys() []string             { return nil }
func (h headerMap) Values(key string) []string { return []string{h[key]} }

type headerTransporter struct {
	op          string
	replyHeader headerMap
}

func (f *headerTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (f *headerTransporter) Endpoint() string                { return "http://127.0.0.1:8000" }
func (f *headerTransporter) Operation() string               { return f.op }
func (f *headerTransporter) RequestHeader() transport.Header { return headerMap{} }
func (f *headerTransporter) ReplyHeader() transport.Header   { return f.replyHeader }

func TestTraceIDHeaderMiddleware(t *testing.T) {
	traceID, _ := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	spanID, _ := trace.SpanIDFromHex("0102030405060708")
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
		Remote:  true,
	})
	tr := &headerTransporter{op: "/op/test", replyHeader: headerMap{}}
	ctx := transport.NewServerContext(trace.ContextWithSpanContext(context.Background(), sc), tr)

	h := TraceIDHeaderMiddleware()(func(ctx context.Context, req any) (any, error) {
		return nil, kerrors.Forbidden("DENIED", "forbidden")
	})
	_, _ = h(ctx, nil)

	if got := tr.replyHeader.Get(HeaderTraceID); got != traceID.String() {
		t.Fatalf("expected X-Trace-Id=%s even on error response, got %q", traceID.String(), got)
	}
}

func TestAccessLogMiddlewareNoPasswordLeak(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	tr := &headerTransporter{op: "/api.bff.v1.AuthService/Login", replyHeader: headerMap{}}
	ctx := transport.NewServerContext(context.Background(), tr)

	type secretReq struct {
		Username string
		Password string
	}
	h := AccessLogMiddleware(logger)(func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	if _, err := h(ctx, &secretReq{Username: "admin", Password: "SuperSecretPassword!@#"}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	logged := buf.String()
	if strings.Contains(logged, "SuperSecretPassword") {
		t.Fatalf("access log leaked raw password! log=%s", logged)
	}
	if !strings.Contains(logged, "/api.bff.v1.AuthService/Login") {
		t.Fatalf("expected operation in access log, got %s", logged)
	}
}

func TestCORSFilterExposesTraceIDHeader(t *testing.T) {
	filter := CORSFilter(CORSOptions{
		Enabled:      true,
		AllowOrigins: []string{"https://admin.example.com"},
	})
	handler := filter(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusOK)
	}))

	req := httptest.NewRequest(stdhttp.MethodGet, "/v1/users/me", nil)
	req.Header.Set("Origin", "https://admin.example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got, HeaderTraceID) {
		t.Fatalf("expected Access-Control-Expose-Headers to contain %s, got %q", HeaderTraceID, got)
	}
}

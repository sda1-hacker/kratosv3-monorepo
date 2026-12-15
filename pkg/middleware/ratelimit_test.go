package middleware

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/transport"
	"github.com/redis/go-redis/v9"
)

type fakeTransporter struct {
	op string
}

func (f fakeTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (f fakeTransporter) Endpoint() string                { return "http://127.0.0.1:8000" }
func (f fakeTransporter) Operation() string               { return f.op }
func (f fakeTransporter) RequestHeader() transport.Header { return nil }
func (f fakeTransporter) ReplyHeader() transport.Header   { return nil }

type mockRedisScripter struct {
	allow int64
	err   error
	calls int
}

func (m *mockRedisScripter) Eval(ctx context.Context, _ string, _ []string, _ ...any) *redis.Cmd {
	m.calls++
	cmd := redis.NewCmd(ctx)
	if m.err != nil {
		cmd.SetErr(m.err)
	} else {
		cmd.SetVal(m.allow)
	}
	return cmd
}

func (m *mockRedisScripter) EvalSha(ctx context.Context, _ string, _ []string, _ ...any) *redis.Cmd {
	return m.Eval(ctx, "", nil)
}

func (m *mockRedisScripter) EvalRO(ctx context.Context, _ string, _ []string, _ ...any) *redis.Cmd {
	return m.Eval(ctx, "", nil)
}

func (m *mockRedisScripter) EvalShaRO(ctx context.Context, _ string, _ []string, _ ...any) *redis.Cmd {
	return m.Eval(ctx, "", nil)
}

func (m *mockRedisScripter) ScriptExists(ctx context.Context, _ ...string) *redis.BoolSliceCmd {
	return redis.NewBoolSliceCmd(ctx)
}

func (m *mockRedisScripter) ScriptLoad(ctx context.Context, _ string) *redis.StringCmd {
	return redis.NewStringCmd(ctx)
}

func TestRateLimitManagerLocalScopesAndHotReload(t *testing.T) {
	mgr := NewRateLimitManager(nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	mgr.Update(RateLimitConfig{
		Enabled:     true,
		DefaultMode: RateLimitModeLocal,
		Rules: []RateLimitRule{
			{Operation: "/op/login", Scope: RateLimitScopeIP, QPS: 1, Burst: 1},
			{Operation: "/op/create", Scope: RateLimitScopeUser, QPS: 1, Burst: 2},
			{Operation: "*", Scope: RateLimitScopeGlobal, QPS: 1, Burst: 1},
		},
	})

	noop := func(ctx context.Context, req any) (any, error) { return "ok", nil }

	// 1. 按 IP 隔离：IP A 耗尽桶后不影响 IP B
	var curIP string
	pre := mgr.PreAuthMiddleware(func(context.Context) string { return curIP })(noop)
	loginCtx := transport.NewServerContext(context.Background(), fakeTransporter{op: "/op/login"})

	curIP = "10.0.0.1"
	if _, err := pre(loginCtx, nil); err != nil {
		t.Fatalf("IP A 1st request should pass: %v", err)
	}
	if _, err := pre(loginCtx, nil); err == nil {
		t.Fatalf("IP A 2nd request should be rate-limited")
	}
	curIP = "10.0.0.2"
	if _, err := pre(loginCtx, nil); err != nil {
		t.Fatalf("IP B should NOT be affected by IP A: %v", err)
	}

	// 2. 通配符 "*" 兜底规则对未显式配置的接口生效
	otherCtx := transport.NewServerContext(context.Background(), fakeTransporter{op: "/op/other"})
	if _, err := pre(otherCtx, nil); err != nil {
		t.Fatalf("wildcard 1st request should pass: %v", err)
	}
	if _, err := pre(otherCtx, nil); err == nil {
		t.Fatalf("wildcard 2nd request should be rate-limited")
	}

	// 3. 按 UserID 隔离（PostAuthMiddleware）
	var curUID string
	post := mgr.PostAuthMiddleware(func(context.Context) (string, bool) { return curUID, curUID != "" })(noop)
	createCtx := transport.NewServerContext(context.Background(), fakeTransporter{op: "/op/create"})

	curUID = "101"
	if _, err := post(createCtx, nil); err != nil {
		t.Fatalf("user 101 1st should pass: %v", err)
	}
	if _, err := post(createCtx, nil); err != nil {
		t.Fatalf("user 101 2nd should pass: %v", err)
	}
	if _, err := post(createCtx, nil); err == nil {
		t.Fatalf("user 101 3rd should be rate-limited")
	}
	curUID = "202"
	if _, err := post(createCtx, nil); err != nil {
		t.Fatalf("user 202 should NOT be affected by user 101: %v", err)
	}

	// 4. Nacos 热更新放宽阈值后立即生效
	mgr.Update(RateLimitConfig{
		Enabled:     true,
		DefaultMode: RateLimitModeLocal,
		Rules: []RateLimitRule{
			{Operation: "/op/login", Scope: RateLimitScopeIP, QPS: 50, Burst: 10},
		},
	})
	curIP = "10.0.0.1"
	if _, err := pre(loginCtx, nil); err != nil {
		t.Fatalf("IP A should pass immediately after hot-reloading higher quota: %v", err)
	}
}

func TestRateLimitManagerRedisModeAndFallback(t *testing.T) {
	mgr := NewRateLimitManager(nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	mock := &mockRedisScripter{allow: 0}
	mgr.scripter = mock
	mgr.Update(RateLimitConfig{
		Enabled:     true,
		DefaultMode: RateLimitModeRedis,
		Rules: []RateLimitRule{
			{Operation: "/op/login", Scope: RateLimitScopeIP, Mode: RateLimitModeRedis, QPS: 1, Burst: 1},
		},
	})

	noop := func(ctx context.Context, req any) (any, error) { return "ok", nil }
	pre := mgr.PreAuthMiddleware(func(context.Context) string { return "1.2.3.4" })(noop)
	ctx := transport.NewServerContext(context.Background(), fakeTransporter{op: "/op/login"})

	// Redis Lua 返回 0 -> 触发 429
	if _, err := pre(ctx, nil); err == nil {
		t.Fatalf("expected redis deny (allow=0) to return 429")
	}
	if mock.calls != 1 {
		t.Fatalf("expected 1 redis script call, got %d", mock.calls)
	}

	// Redis Lua 返回 1 -> 放行
	mock.allow = 1
	if _, err := pre(ctx, nil); err != nil {
		t.Fatalf("expected redis allow (allow=1) to pass, got %v", err)
	}

	// Redis 故障报错 -> 自动优雅降级到单机本地令牌桶（第 1 次通过，第 2 次被本地桶拦下）
	mock.err = errors.New("redis connection refused")
	if _, err := pre(ctx, nil); err != nil {
		t.Fatalf("expected fallback to local bucket to allow 1st burst request, got %v", err)
	}
	if _, err := pre(ctx, nil); err == nil {
		t.Fatalf("expected fallback local bucket to reject 2nd burst request")
	}
}

func TestLocalBucketStoreBoundedEviction(t *testing.T) {
	store := newLocalBucketStore(time.Millisecond, 2)
	store.allow("k1", 1, 1)
	store.allow("k2", 1, 1)
	time.Sleep(3 * time.Millisecond)
	store.allow("k3", 1, 1)

	store.mu.Lock()
	size := len(store.buckets)
	store.mu.Unlock()
	if size > 2 {
		t.Fatalf("expected bounded bucket store <= 2, got %d", size)
	}
}

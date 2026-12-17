package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

const (
	// RateLimitModeLocal 单机内存令牌桶（微秒级延迟、零网络开销，适合绝大多数场景）
	RateLimitModeLocal = "local"
	// RateLimitModeRedis Redis + Lua 集群分布式令牌桶（多副本共享精确总配额，Redis 异常自动降级为 local）
	RateLimitModeRedis = "redis"

	// RateLimitScopeGlobal 全接口共享配额（保护后端整体吞吐上限）
	RateLimitScopeGlobal = "global"
	// RateLimitScopeIP 按客户端 IP 独立限流（防单 IP 暴力破解/洪峰，不误伤其他正常用户）
	RateLimitScopeIP = "ip"
	// RateLimitScopeUser 按已登录操作员 user_id 独立限流（在 JWT 鉴权后生效，防单账号脚本刷接口）
	RateLimitScopeUser = "user"
)

// RateLimitConfig 动态路由限流总配置（由 Nacos bff-dynamic.yaml 热更新驱动）
type RateLimitConfig struct {
	Enabled     bool            `json:"enabled"`      // 总开关：false 时跳过所有自定义路由限流
	DefaultMode string          `json:"default_mode"` // 全局默认模式："local"（默认）或 "redis"
	KeyPrefix   string          `json:"key_prefix"`   // Redis Key 前缀，默认 "app:rl"
	Rules       []RateLimitRule `json:"rules"`        // 路由限流规则列表
}

// RateLimitRule 单条路由限流规则（支持任意 Kratos Operation 或通配符 "*"，无需改代码即可热增删）
type RateLimitRule struct {
	Operation string  `json:"operation"` // Kratos Operation，如 "/api.bff.v1.AuthService/Login"，"*" 表示默认兜底规则
	Scope     string  `json:"scope"`     // 限流维度："global" / "ip" / "user"（默认 "ip"）
	Mode      string  `json:"mode"`      // 限流引擎："local" / "redis"（留空则继承 RateLimitConfig.DefaultMode）
	QPS       float64 `json:"qps"`       // 每秒补充令牌数（支持小数，如 0.5 表示 2 秒 1 次）
	Burst     int     `json:"burst"`     // 令牌桶最大突发容量
}

// redisTokenBucketScript 原子化 Redis + Lua 令牌桶脚本：
// 1. 读取桶内剩余令牌数 tokens 与上次刷新时间 ts
// 2. 按经过时间匀速补充令牌，封顶为 burst
// 3. 若 tokens >= 1 则扣减 1 并返回 1（放行），否则返回 0（限流）
// 4. 刷新 PEXPIRE，自动清理不活跃的 IP / 用户 Key，防止 Redis 内存泄漏
var redisTokenBucketScript = redis.NewScript(`
local key = KEYS[1]
local qps = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local ttl_ms = tonumber(ARGV[4])

local data = redis.call("HMGET", key, "tokens", "ts")
local tokens = tonumber(data[1])
local last_ts = tonumber(data[2])

if tokens == nil or last_ts == nil then
	tokens = burst
	last_ts = now
else
	local elapsed = math.max(0, now - last_ts)
	tokens = math.min(burst, tokens + (elapsed * qps / 1000.0))
	last_ts = now
end

local allowed = 0
if tokens >= 1.0 then
	tokens = tokens - 1.0
	allowed = 1
end

redis.call("HSET", key, "tokens", tostring(tokens), "ts", tostring(last_ts))
redis.call("PEXPIRE", key, ttl_ms)
return allowed
`)

type compiledRateLimitConfig struct {
	enabled      bool
	defaultMode  string
	keyPrefix    string
	preExact     map[string][]RateLimitRule // 鉴权前生效（global / ip）精确匹配规则
	preWildcard  []RateLimitRule            // 鉴权前生效（global / ip）通配符 "*" 兜底规则
	postExact    map[string][]RateLimitRule // 鉴权后生效（user）精确匹配规则
	postWildcard []RateLimitRule            // 鉴权后生效（user）通配符 "*" 兜底规则
}

// RateLimitManager 双模式（Local 内存 + Redis Lua 集群）规则驱动动态限流管理器
type RateLimitManager struct {
	cfg      atomic.Pointer[compiledRateLimitConfig]
	local    *localBucketStore
	scripter redis.Scripter
	logger   *slog.Logger
}

// NewRateLimitManager 创建动态限流管理器。
// rdb 可传 nil（仅使用 local 模式）；当 rdb 非 nil 时支持按规则或全局开启 redis 分布式集群限流。
func NewRateLimitManager(rdb *redis.Client, logger *slog.Logger) *RateLimitManager {
	if logger == nil {
		logger = slog.Default()
	}
	m := &RateLimitManager{
		local:  newLocalBucketStore(10*time.Minute, 10000),
		logger: logger,
	}
	if rdb != nil {
		m.scripter = rdb
	}
	m.Update(RateLimitConfig{Enabled: false, DefaultMode: RateLimitModeLocal})
	return m
}

// Update 原子热更新限流规则表（由 Nacos onChange 回调触发，并发安全、零重启生效）
func (m *RateLimitManager) Update(cfg RateLimitConfig) {
	compiled := compileRateLimitConfig(cfg)
	m.cfg.Store(compiled)
}

func compileRateLimitConfig(cfg RateLimitConfig) *compiledRateLimitConfig {
	defaultMode := normalizeMode(cfg.DefaultMode)
	if defaultMode == "" {
		defaultMode = RateLimitModeLocal
	}
	prefix := strings.TrimSpace(cfg.KeyPrefix)
	if prefix == "" {
		prefix = "app:rl"
	}

	out := &compiledRateLimitConfig{
		enabled:     cfg.Enabled,
		defaultMode: defaultMode,
		keyPrefix:   prefix,
		preExact:    make(map[string][]RateLimitRule),
		postExact:   make(map[string][]RateLimitRule),
	}

	for _, raw := range cfg.Rules {
		op := strings.TrimSpace(raw.Operation)
		if op == "" || raw.QPS <= 0 {
			continue
		}
		burst := raw.Burst
		if burst <= 0 {
			burst = int(math.Ceil(raw.QPS))
			if burst < 1 {
				burst = 1
			}
		}
		scope := normalizeScope(raw.Scope)
		mode := normalizeMode(raw.Mode)
		if mode == "" {
			mode = defaultMode
		}
		rule := RateLimitRule{
			Operation: op,
			Scope:     scope,
			Mode:      mode,
			QPS:       raw.QPS,
			Burst:     burst,
		}

		if scope == RateLimitScopeUser {
			if op == "*" {
				out.postWildcard = append(out.postWildcard, rule)
			} else {
				out.postExact[op] = append(out.postExact[op], rule)
			}
		} else {
			if op == "*" {
				out.preWildcard = append(out.preWildcard, rule)
			} else {
				out.preExact[op] = append(out.preExact[op], rule)
			}
		}
	}
	return out
}

// PreAuthMiddleware 挂在 JWT 鉴权之前，执行所有 scope 为 "global" 和 "ip" 的限流规则，
// 在最外层挡掉匿名洪水流量与单 IP 暴力破解。
func (m *RateLimitManager) PreAuthMiddleware(clientIPFn func(context.Context) string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			cfg := m.cfg.Load()
			if cfg == nil || !cfg.enabled {
				return handler(ctx, req)
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}
			op := tr.Operation()
			rules := cfg.preExact[op]
			if len(rules) == 0 {
				rules = cfg.preWildcard
			}
			if len(rules) == 0 {
				return handler(ctx, req)
			}

			var clientIP string
			for _, rule := range rules {
				identity := "all"
				if rule.Scope == RateLimitScopeIP {
					if clientIP == "" && clientIPFn != nil {
						clientIP = clientIPFn(ctx)
					}
					if clientIP == "" {
						clientIP = "unknown"
					}
					identity = clientIP
				}
				if !m.allow(ctx, cfg.keyPrefix, op, rule, identity) {
					return nil, ratelimit.ErrLimitExceed
				}
			}
			return handler(ctx, req)
		}
	}
}

// PostAuthMiddleware 挂在 JWT + IAM 鉴权之后，执行所有 scope 为 "user" 的限流规则，
// 按已认证用户的 user_id 隔离配额。
func (m *RateLimitManager) PostAuthMiddleware(userIDFn func(context.Context) (string, bool)) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			cfg := m.cfg.Load()
			if cfg == nil || !cfg.enabled {
				return handler(ctx, req)
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}
			op := tr.Operation()
			rules := cfg.postExact[op]
			if len(rules) == 0 {
				rules = cfg.postWildcard
			}
			if len(rules) == 0 {
				return handler(ctx, req)
			}
			if userIDFn == nil {
				return handler(ctx, req)
			}
			uid, ok := userIDFn(ctx)
			if !ok || uid == "" {
				return handler(ctx, req)
			}
			for _, rule := range rules {
				if !m.allow(ctx, cfg.keyPrefix, op, rule, uid) {
					return nil, ratelimit.ErrLimitExceed
				}
			}
			return handler(ctx, req)
		}
	}
}

func (m *RateLimitManager) allow(ctx context.Context, prefix, op string, rule RateLimitRule, identity string) bool {
	if rule.Mode == RateLimitModeRedis {
		return m.allowRedis(ctx, prefix, op, rule, identity)
	}
	return m.allowLocal(op, rule, identity)
}

func (m *RateLimitManager) allowLocal(op string, rule RateLimitRule, identity string) bool {
	// 将 QPS 与 Burst 编入 Key：规则热变更时自然切换到新配额桶，未变更的规则保持原桶连续性
	bucketKey := fmt.Sprintf("%s|%s|%s|%.4f|%d", rule.Scope, op, identity, rule.QPS, rule.Burst)
	return m.local.allow(bucketKey, rule.QPS, rule.Burst)
}

func (m *RateLimitManager) allowRedis(ctx context.Context, prefix, op string, rule RateLimitRule, identity string) bool {
	if m.scripter == nil {
		// 未配置或禁用 Redis 时，自动降级为单机内存令牌桶，保障限流能力不断档
		return m.allowLocal(op, rule, identity)
	}
	// 将 QPS 与 Burst 编入 Redis Key，避免同一接口配置多条不同配额规则时互相踩桶
	redisKey := fmt.Sprintf("%s:%s:%s:%s:%.4f:%d", prefix, rule.Scope, op, identity, rule.QPS, rule.Burst)
	// TTL 取“填满整桶所需时间的 2 倍”与 10 秒中的较大值，避免热键过早丢弃或冷键堆积
	fillMs := int64(math.Ceil(float64(rule.Burst)/rule.QPS*1000)) * 2
	if fillMs < 10000 {
		fillMs = 10000
	}
	runCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	res, err := redisTokenBucketScript.Run(
		runCtx,
		m.scripter,
		[]string{redisKey},
		rule.QPS,
		rule.Burst,
		time.Now().UnixMilli(),
		fillMs,
	).Int()
	if err != nil {
		m.logger.Warn("redis rate limit failed, falling back to local token bucket",
			slog.String("operation", op),
			slog.String("scope", rule.Scope),
			slog.Any("err", err),
		)
		return m.allowLocal(op, rule, identity)
	}
	return res == 1
}

func normalizeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case RateLimitModeLocal:
		return RateLimitModeLocal
	case RateLimitModeRedis:
		return RateLimitModeRedis
	default:
		return ""
	}
}

func normalizeScope(scope string) string {
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case RateLimitScopeGlobal:
		return RateLimitScopeGlobal
	case RateLimitScopeUser:
		return RateLimitScopeUser
	default:
		return RateLimitScopeIP
	}
}

// === 防 OOM 的单机多桶存储（带空闲 TTL 与最大容量淘汰） ===

type localBucketEntry struct {
	limiter  *rate.Limiter
	lastSeen int64 // UnixNano，记录最近活跃时间用于惰性淘汰
}

type localBucketStore struct {
	mu         sync.Mutex
	buckets    map[string]*localBucketEntry
	idleTTL    time.Duration
	maxEntries int
}

func newLocalBucketStore(idleTTL time.Duration, maxEntries int) *localBucketStore {
	return &localBucketStore{
		buckets:    make(map[string]*localBucketEntry),
		idleTTL:    idleTTL,
		maxEntries: maxEntries,
	}
}

func (s *localBucketStore) allow(key string, qps float64, burst int) bool {
	now := time.Now().UnixNano()
	s.mu.Lock()
	entry, ok := s.buckets[key]
	if !ok {
		if len(s.buckets) >= s.maxEntries {
			s.evictLocked(now)
		}
		entry = &localBucketEntry{
			limiter:  rate.NewLimiter(rate.Limit(qps), burst),
			lastSeen: now,
		}
		s.buckets[key] = entry
	} else {
		entry.lastSeen = now
	}
	lim := entry.limiter
	s.mu.Unlock()
	return lim.Allow()
}

func (s *localBucketStore) evictLocked(nowNano int64) {
	cutoff := nowNano - s.idleTTL.Nanoseconds()
	for k, v := range s.buckets {
		if v.lastSeen < cutoff {
			delete(s.buckets, k)
		}
	}
	// 若全量桶均在活跃期内仍超容量，淘汰最久未访问的一条，保证内存严格有界
	if len(s.buckets) >= s.maxEntries {
		var (
			oldestKey string
			oldestTs  int64 = math.MaxInt64
		)
		for k, v := range s.buckets {
			if v.lastSeen < oldestTs {
				oldestTs = v.lastSeen
				oldestKey = k
			}
		}
		if oldestKey != "" {
			delete(s.buckets, oldestKey)
		}
	}
}

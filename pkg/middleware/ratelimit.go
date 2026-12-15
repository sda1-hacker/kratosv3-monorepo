package middleware

import (
	"github.com/go-kratos/kratos/v3/middleware/ratelimit"
	"golang.org/x/time/rate"
)

type tokenBucketLimiter struct {
	limiter *rate.Limiter
}

// NewTokenBucketLimiter 创建精确 QPS 令牌桶限流器
// qps: 每秒补充几个令牌；burst: 允许的最大突发请求数
func NewTokenBucketLimiter(qps float64, burst int) ratelimit.Limiter {
	return &tokenBucketLimiter{
		limiter: rate.NewLimiter(rate.Limit(qps), burst),
	}
}

// Allow 实现 Kratos ratelimit.Limiter 接口
func (l *tokenBucketLimiter) Allow() (ratelimit.DoneFunc, error) {
	if !l.limiter.Allow() {
		return nil, ratelimit.ErrLimitExceed
	}
	return func(ratelimit.DoneInfo) {}, nil
}

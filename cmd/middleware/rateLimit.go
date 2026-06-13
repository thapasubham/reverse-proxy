package middleware

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type TokenBucketLimiter struct {
	rate          float64 // tokens added per second
	capacity      float64 // max tokens the bucket holds
	tokens        float64
	lastTimestamp time.Time
	mu            sync.Mutex
}

func NewTokenBucketLimiter(rate, capacity float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		rate:          rate,
		capacity:      capacity,
		tokens:        capacity,
		lastTimestamp: time.Now(),
	}
}

func (limiter *TokenBucketLimiter) Allow() (bool, time.Duration) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(limiter.lastTimestamp).Seconds()
	limiter.tokens += elapsed * limiter.rate

	if limiter.tokens > limiter.capacity {
		limiter.tokens = limiter.capacity
	}
	limiter.lastTimestamp = now

	if limiter.tokens >= 1 {
		limiter.tokens--
		return true, 0
	}

	if limiter.rate <= 0 {
		return false, time.Hour
	}

	waitTime := time.Duration((1-limiter.tokens)/limiter.rate) * time.Second
	return false, waitTime
}

type ipRateLimiter struct {
	limiters map[string]*TokenBucketLimiter
	rate     float64
	capacity float64
	mu       sync.Mutex
}

func newIPRateLimiter(rate, capacity float64) *ipRateLimiter {
	return &ipRateLimiter{
		limiters: make(map[string]*TokenBucketLimiter),
		rate:     rate,
		capacity: capacity,
	}
}

func (rl *ipRateLimiter) getLimiter(ip string) *TokenBucketLimiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, ok := rl.limiters[ip]
	if ok {
		return limiter
	}

	limiter = NewTokenBucketLimiter(rl.rate, rl.capacity)
	rl.limiters[ip] = limiter
	return limiter
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func RateLimit(rate, capacity float64) func(http.Handler) http.Handler {
	rl := newIPRateLimiter(rate, capacity)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limiter := rl.getLimiter(clientIP(r))
			allowed, retryAfter := limiter.Allow()
			if !allowed {
				if retryAfter > 0 {
					w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())+1))
				}
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

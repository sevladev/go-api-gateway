package middleware

import (
	"context"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/sevladev/go-api-gateway/internal/config"
)

type bucket struct {
	tokens     float64
	maxTokens  float64
	refillRate float64
	lastRefill time.Time
	lastAccess time.Time
	mu         sync.Mutex
}

func (b *bucket) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * b.refillRate
	if b.tokens > b.maxTokens {
		b.tokens = b.maxTokens
	}
	b.lastRefill = now
	b.lastAccess = now

	if b.tokens < 1 {
		return false
	}

	b.tokens--
	return true
}

type rateLimiter struct {
	buckets    sync.Map
	maxTokens  float64
	refillRate float64
}

func newRateLimiter(cfg config.RateLimitConfig) *rateLimiter {
	return &rateLimiter{
		maxTokens:  float64(cfg.Burst),
		refillRate: float64(cfg.RequestsPerSecond),
	}
}

func (rl *rateLimiter) getBucket(ip string) *bucket {
	if v, ok := rl.buckets.Load(ip); ok {
		return v.(*bucket)
	}

	b := &bucket{
		tokens:     rl.maxTokens,
		maxTokens:  rl.maxTokens,
		refillRate: rl.refillRate,
		lastRefill: time.Now(),
		lastAccess: time.Now(),
	}

	actual, _ := rl.buckets.LoadOrStore(ip, b)
	return actual.(*bucket)
}

func (rl *rateLimiter) cleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			threshold := time.Now().Add(-5 * time.Minute)
			rl.buckets.Range(func(key, value any) bool {
				b := value.(*bucket)
				b.mu.Lock()
				inactive := b.lastAccess.Before(threshold)
				b.mu.Unlock()
				if inactive {
					rl.buckets.Delete(key)
				}
				return true
			})
		}
	}
}

func RateLimit(ctx context.Context, cfg config.RateLimitConfig) Middleware {
	rl := newRateLimiter(cfg)

	cleanupInterval := cfg.CleanupInterval
	if cleanupInterval == 0 {
		cleanupInterval = time.Minute
	}
	go rl.cleanup(ctx, cleanupInterval)

	log.Printf("[rate-limit] %d req/s, burst %d", cfg.RequestsPerSecond, cfg.Burst)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if ip == "" {
				ip = r.RemoteAddr
			}

			if !rl.getBucket(ip).allow() {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

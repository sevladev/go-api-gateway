package middleware

import (
	"bytes"
	"context"
	"log"
	"net/http"

	"github.com/sevladev/go-api-gateway/internal/cache"
	"github.com/sevladev/go-api-gateway/internal/config"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.body.Write(b)
	return rr.ResponseWriter.Write(b)
}

func Cache(ctx context.Context, cfg config.CacheConfig) Middleware {
	c := cache.New(cfg.TTL, cfg.MaxEntries)
	go c.StartEviction(ctx)

	log.Printf("[cache] enabled, ttl %s, max %d entries", cfg.TTL, cfg.MaxEntries)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}

			if r.Header.Get("Cache-Control") == "no-cache" {
				w.Header().Set("X-Cache", "MISS")
				next.ServeHTTP(w, r)
				return
			}

			key := cache.BuildKey(r.Method, r.URL.Path, r.URL.RawQuery)

			if entry, ok := c.Get(key); ok {
				for k, vals := range entry.Headers {
					for _, v := range vals {
						w.Header().Set(k, v)
					}
				}
				w.Header().Set("X-Cache", "HIT")
				w.WriteHeader(entry.StatusCode)
				w.Write(entry.Body)
				return
			}

			rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rec, r)

			w.Header().Set("X-Cache", "MISS")

			if rec.statusCode < 400 {
				c.Set(key, rec.statusCode, rec.Header(), rec.body.Bytes())
			}
		})
	}
}

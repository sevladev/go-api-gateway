package middleware

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}

func Logger() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			if r.Header.Get("X-Request-ID") == "" {
				r.Header.Set("X-Request-ID", generateRequestID())
			}
			reqID := r.Header.Get("X-Request-ID")

			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rw, r)

			elapsed := float64(time.Since(start).Microseconds()) / 1000.0
			log.Printf("[gateway] %s %s -> %d (%.2fms) req_id=%s",
				r.Method,
				r.URL.Path,
				rw.statusCode,
				elapsed,
				reqID,
			)
		})
	}
}

func generateRequestID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

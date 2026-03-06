package middleware

import (
	"net/http"
	"strings"

	"github.com/sevladev/go-api-gateway/internal/auth"
)

func Auth(secret []byte, issuer string, publicPaths []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, p := range publicPaths {
				if r.URL.Path == p || strings.HasPrefix(r.URL.Path, p+"/") {
					next.ServeHTTP(w, r)
					return
				}
			}

			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(header, "Bearer ")
			claims, err := auth.Validate(token, secret, issuer)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}

			if claims.Sub != "" {
				r.Header.Set("X-User-ID", claims.Sub)
			}

			next.ServeHTTP(w, r)
		})
	}
}

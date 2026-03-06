package proxy

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/sevladev/go-api-gateway/internal/balancer"
)

type ProxyPool struct {
	proxies     map[string]*httputil.ReverseProxy
	balancer    balancer.Balancer
	stripPrefix string
	mu          sync.RWMutex
}

func NewProxyPool(b balancer.Balancer, stripPrefix string, targets []balancer.Target) (*ProxyPool, error) {
	pool := &ProxyPool{
		proxies:     make(map[string]*httputil.ReverseProxy),
		balancer:    b,
		stripPrefix: stripPrefix,
	}

	for _, t := range targets {
		if err := pool.addProxy(t.URL); err != nil {
			return nil, err
		}
	}

	return pool, nil
}

func (p *ProxyPool) addProxy(targetURL string) error {
	target, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("parsing target url %q: %w", targetURL, err)
	}

	rp := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host

			if p.stripPrefix != "" {
				req.URL.Path = strings.TrimPrefix(req.URL.Path, p.stripPrefix)
				if req.URL.Path == "" {
					req.URL.Path = "/"
				}
			}

			if clientIP := req.RemoteAddr; clientIP != "" {
				prior := req.Header.Get("X-Forwarded-For")
				if prior != "" {
					clientIP = prior + ", " + clientIP
				}
				req.Header.Set("X-Forwarded-For", clientIP)
			}

			req.Header.Set("X-Forwarded-Host", req.Host)

			if req.Header.Get("X-Request-ID") == "" {
				req.Header.Set("X-Request-ID", generateRequestID())
			}
		},
		ErrorHandler: func(w http.ResponseWriter, req *http.Request, err error) {
			log.Printf("[proxy] error forwarding to %s: %v", target.Host, err)
			http.Error(w, "bad gateway", http.StatusBadGateway)
		},
	}

	p.mu.Lock()
	p.proxies[targetURL] = rp
	p.mu.Unlock()

	return nil
}

func (p *ProxyPool) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	target := p.balancer.Next()
	if target == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}

	p.mu.RLock()
	rp, ok := p.proxies[target.URL]
	p.mu.RUnlock()

	if !ok {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}

	rp.ServeHTTP(w, req)
}

func generateRequestID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

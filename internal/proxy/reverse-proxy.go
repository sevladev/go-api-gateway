package proxy

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/sevladev/go-api-gateway/internal/balancer"
	"github.com/sevladev/go-api-gateway/internal/circuitbreaker"
)

type ProxyPool struct {
	proxies     map[string]*httputil.ReverseProxy
	balancer    balancer.Balancer
	cbManager   *circuitbreaker.Manager
	stripPrefix string
	targetCount int
	mu          sync.RWMutex
}

func NewProxyPool(b balancer.Balancer, cbManager *circuitbreaker.Manager, stripPrefix string, targets []balancer.Target) (*ProxyPool, error) {
	pool := &ProxyPool{
		proxies:     make(map[string]*httputil.ReverseProxy),
		balancer:    b,
		cbManager:   cbManager,
		stripPrefix: stripPrefix,
		targetCount: len(targets),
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

	cb := p.cbManager.Get(targetURL)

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
		},
		ModifyResponse: func(resp *http.Response) error {
			if resp.StatusCode >= 500 {
				cb.RecordFailure()
			} else {
				cb.RecordSuccess()
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, req *http.Request, err error) {
			cb.RecordFailure()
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
	for i := 0; i < p.targetCount; i++ {
		target := p.balancer.Next()
		if target == nil {
			break
		}

		cb := p.cbManager.Get(target.URL)
		if !cb.Allow() {
			continue
		}

		p.mu.RLock()
		rp, ok := p.proxies[target.URL]
		p.mu.RUnlock()

		if !ok {
			continue
		}

		rp.ServeHTTP(w, req)
		return
	}

	http.Error(w, "service unavailable", http.StatusServiceUnavailable)
}

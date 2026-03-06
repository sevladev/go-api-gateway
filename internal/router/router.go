package router

import (
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/sevladev/go-api-gateway/internal/balancer"
	"github.com/sevladev/go-api-gateway/internal/circuitbreaker"
	"github.com/sevladev/go-api-gateway/internal/config"
	"github.com/sevladev/go-api-gateway/internal/middleware"
	"github.com/sevladev/go-api-gateway/internal/proxy"
)

type route struct {
	prefix  string
	handler http.Handler
}

type Router struct {
	routes []route
}

func New(cfg *config.Config, cbManager *circuitbreaker.Manager) (*Router, error) {
	var routes []route

	for _, svc := range cfg.Services {
		b := balancer.New(svc.Strategy, svc.Targets)

		stripPrefix := ""
		if svc.StripPrefix {
			stripPrefix = svc.Prefix
		}

		var targets []balancer.Target
		for _, t := range svc.Targets {
			targets = append(targets, balancer.Target{URL: t.URL, Weight: t.Weight, Alive: true})
		}

		pool, err := proxy.NewProxyPool(b, cbManager, stripPrefix, targets)
		if err != nil {
			return nil, err
		}

		var handler http.Handler = pool

		if svc.AuthRequired && cfg.Auth.Secret != "" {
			handler = middleware.Auth(
				[]byte(cfg.Auth.Secret),
				cfg.Auth.Issuer,
				svc.PublicPaths,
			)(handler)
			log.Printf("[auth] %s requires authentication (public: %v)", svc.Prefix, svc.PublicPaths)
		}

		routes = append(routes, route{
			prefix:  svc.Prefix,
			handler: handler,
		})

		strategy := svc.Strategy
		if strategy == "" {
			strategy = "round-robin"
		}

		var targetURLs []string
		for _, t := range svc.Targets {
			targetURLs = append(targetURLs, t.URL)
		}
		log.Printf("[router] %s -> %v (%s)", svc.Prefix, targetURLs, strategy)
	}

	sort.Slice(routes, func(i, j int) bool {
		return len(routes[i].prefix) > len(routes[j].prefix)
	})

	return &Router{routes: routes}, nil
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	for _, rt := range r.routes {
		if strings.HasPrefix(req.URL.Path, rt.prefix) {
			rt.handler.ServeHTTP(w, req)
			return
		}
	}

	http.NotFound(w, req)
}

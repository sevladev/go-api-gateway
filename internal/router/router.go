package router

import (
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/sevladev/go-api-gateway/internal/config"
	"github.com/sevladev/go-api-gateway/internal/proxy"
)

type route struct {
	prefix      string
	stripPrefix string
	handler     http.Handler
}

type Router struct {
	routes []route
}

func New(services []config.ServiceConfig) (*Router, error) {
	var routes []route

	for _, svc := range services {
		target := svc.Targets[0]

		stripPrefix := ""
		if svc.StripPrefix {
			stripPrefix = svc.Prefix
		}

		handler, err := proxy.NewProxy(target.URL, stripPrefix)
		if err != nil {
			return nil, err
		}

		routes = append(routes, route{
			prefix:      svc.Prefix,
			stripPrefix: stripPrefix,
			handler:     handler,
		})

		log.Printf("[router] %s -> %s", svc.Prefix, target.URL)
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

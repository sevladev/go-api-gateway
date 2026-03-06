package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sevladev/go-api-gateway/internal/circuitbreaker"
	"github.com/sevladev/go-api-gateway/internal/config"
	"github.com/sevladev/go-api-gateway/internal/health"
	"github.com/sevladev/go-api-gateway/internal/middleware"
	"github.com/sevladev/go-api-gateway/internal/router"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	cbManager := circuitbreaker.NewManager(cfg.CircuitBreaker)

	r, err := router.New(cfg, cbManager)
	if err != nil {
		log.Fatalf("failed to create router: %v", err)
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	middlewares := []middleware.Middleware{
		middleware.Logger(),
		middleware.CORS(cfg.CORS),
		middleware.RateLimit(ctx, cfg.RateLimit),
	}

	if cfg.Cache.Enabled {
		middlewares = append(middlewares, middleware.Cache(ctx, cfg.Cache))
	}

	gatewayHandler := middleware.Chain(r, middlewares...)

	mux := http.NewServeMux()

	if cfg.HealthCheck.Enabled {
		checker := health.NewChecker(cfg.HealthCheck)
		for _, tb := range r.Targets {
			checker.Register(tb.URL, tb.Balancer)
		}
		go checker.Start(ctx)
		mux.Handle("/gateway/health", checker)
	}

	mux.Handle("/", gatewayHandler)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Printf("[gateway] listening on :%d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[gateway] shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}

	log.Println("[gateway] stopped")
}

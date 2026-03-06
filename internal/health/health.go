package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/sevladev/go-api-gateway/internal/balancer"
	"github.com/sevladev/go-api-gateway/internal/config"
)

type targetStatus struct {
	URL       string `json:"url"`
	Alive     bool   `json:"alive"`
	failCount int
}

type Checker struct {
	targets            []*targetStatus
	balancers          map[string]balancer.Balancer
	path               string
	interval           time.Duration
	timeout            time.Duration
	unhealthyThreshold int
	mu                 sync.RWMutex
}

func NewChecker(cfg config.HealthCheckConfig) *Checker {
	return &Checker{
		balancers:          make(map[string]balancer.Balancer),
		path:               cfg.Path,
		interval:           cfg.Interval,
		timeout:            cfg.Timeout,
		unhealthyThreshold: cfg.UnhealthyThreshold,
	}
}

func (c *Checker) Register(targetURL string, b balancer.Balancer) {
	c.targets = append(c.targets, &targetStatus{URL: targetURL, Alive: true})
	c.balancers[targetURL] = b
}

func (c *Checker) Start(ctx context.Context) {
	for _, t := range c.targets {
		go c.monitor(ctx, t)
	}
	log.Printf("[health] monitoring %d targets every %s", len(c.targets), c.interval)
}

func (c *Checker) monitor(ctx context.Context, t *targetStatus) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			alive := c.check(t.URL)

			c.mu.Lock()
			if alive {
				if !t.Alive {
					log.Printf("[health] %s UP", t.URL)
				}
				t.Alive = true
				t.failCount = 0
				if b, ok := c.balancers[t.URL]; ok {
					b.SetAlive(t.URL, true)
				}
			} else {
				t.failCount++
				if t.Alive && t.failCount >= c.unhealthyThreshold {
					log.Printf("[health] %s DOWN (%d consecutive failures)", t.URL, t.failCount)
					t.Alive = false
					if b, ok := c.balancers[t.URL]; ok {
						b.SetAlive(t.URL, false)
					}
				}
			}
			c.mu.Unlock()
		}
	}
}

func (c *Checker) check(targetURL string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	url := fmt.Sprintf("%s%s", targetURL, c.path)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (c *Checker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"targets": c.targets,
	})
}

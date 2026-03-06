package circuitbreaker

import (
	"sync"
	"time"

	"github.com/sevladev/go-api-gateway/internal/config"
)

type Manager struct {
	breakers         sync.Map
	failureThreshold int
	timeout          time.Duration
}

func NewManager(cfg config.CircuitBreakerConfig) *Manager {
	return &Manager{
		failureThreshold: cfg.FailureThreshold,
		timeout:          cfg.Timeout,
	}
}

func (m *Manager) Get(targetURL string) *CircuitBreaker {
	if v, ok := m.breakers.Load(targetURL); ok {
		return v.(*CircuitBreaker)
	}

	cb := New(targetURL, m.failureThreshold, m.timeout)
	actual, _ := m.breakers.LoadOrStore(targetURL, cb)
	return actual.(*CircuitBreaker)
}

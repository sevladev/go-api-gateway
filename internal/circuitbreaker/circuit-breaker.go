package circuitbreaker

import (
	"log"
	"sync"
	"time"
)

type State int

const (
	Closed   State = iota
	Open
	HalfOpen
)

func (s State) String() string {
	switch s {
	case Closed:
		return "CLOSED"
	case Open:
		return "OPEN"
	case HalfOpen:
		return "HALF-OPEN"
	default:
		return "UNKNOWN"
	}
}

type CircuitBreaker struct {
	targetURL        string
	state            State
	failureCount     int
	failureThreshold int
	timeout          time.Duration
	lastFailure      time.Time
	mu               sync.Mutex
}

func New(targetURL string, threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		targetURL:        targetURL,
		state:            Closed,
		failureThreshold: threshold,
		timeout:          timeout,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case Closed:
		return true
	case Open:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.setState(HalfOpen)
			return true
		}
		return false
	case HalfOpen:
		return true
	}

	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == HalfOpen {
		cb.setState(Closed)
	}
	cb.failureCount = 0
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailure = time.Now()

	switch cb.state {
	case Closed:
		if cb.failureCount >= cb.failureThreshold {
			cb.setState(Open)
		}
	case HalfOpen:
		cb.setState(Open)
	}
}

func (cb *CircuitBreaker) setState(newState State) {
	old := cb.state
	cb.state = newState
	log.Printf("[circuit-breaker] %s %s -> %s", cb.targetURL, old, newState)
}

package balancer

import (
	"sync"
	"sync/atomic"
)

type RoundRobin struct {
	targets []*Target
	counter atomic.Uint64
	mu      sync.RWMutex
}

func NewRoundRobin(targets []*Target) *RoundRobin {
	return &RoundRobin{targets: targets}
}

func (rr *RoundRobin) Next() *Target {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	if len(rr.targets) == 0 {
		return nil
	}

	total := uint64(len(rr.targets))
	start := rr.counter.Add(1) - 1

	for i := uint64(0); i < total; i++ {
		idx := (start + i) % total
		if rr.targets[idx].Alive {
			return rr.targets[idx]
		}
	}

	return nil
}

func (rr *RoundRobin) AddTarget(target *Target) {
	rr.mu.Lock()
	defer rr.mu.Unlock()
	rr.targets = append(rr.targets, target)
}

func (rr *RoundRobin) RemoveTarget(url string) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	for i, t := range rr.targets {
		if t.URL == url {
			rr.targets = append(rr.targets[:i], rr.targets[i+1:]...)
			return
		}
	}
}

func (rr *RoundRobin) SetAlive(url string, alive bool) {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	for _, t := range rr.targets {
		if t.URL == url {
			t.Alive = alive
			return
		}
	}
}

package balancer

import "sync"

type weightedTarget struct {
	target        *Target
	currentWeight int
}

type WeightedRoundRobin struct {
	targets []*weightedTarget
	mu      sync.Mutex
}

func NewWeightedRoundRobin(targets []*Target) *WeightedRoundRobin {
	var wt []*weightedTarget
	for _, t := range targets {
		wt = append(wt, &weightedTarget{target: t})
	}
	return &WeightedRoundRobin{targets: wt}
}

func (wrr *WeightedRoundRobin) Next() *Target {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	if len(wrr.targets) == 0 {
		return nil
	}

	totalWeight := 0
	for _, wt := range wrr.targets {
		if wt.target.Alive {
			totalWeight += wt.target.Weight
		}
	}

	if totalWeight == 0 {
		return nil
	}

	var best *weightedTarget
	for _, wt := range wrr.targets {
		if !wt.target.Alive {
			continue
		}
		wt.currentWeight += wt.target.Weight
		if best == nil || wt.currentWeight > best.currentWeight {
			best = wt
		}
	}

	best.currentWeight -= totalWeight
	return best.target
}

func (wrr *WeightedRoundRobin) AddTarget(target *Target) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()
	wrr.targets = append(wrr.targets, &weightedTarget{target: target})
}

func (wrr *WeightedRoundRobin) RemoveTarget(url string) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	for i, wt := range wrr.targets {
		if wt.target.URL == url {
			wrr.targets = append(wrr.targets[:i], wrr.targets[i+1:]...)
			return
		}
	}
}

func (wrr *WeightedRoundRobin) SetAlive(url string, alive bool) {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	for _, wt := range wrr.targets {
		if wt.target.URL == url {
			wt.target.Alive = alive
			return
		}
	}
}

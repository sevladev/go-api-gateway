package balancer

import "github.com/sevladev/go-api-gateway/internal/config"

type Target struct {
	URL    string
	Weight int
	Alive  bool
}

type Balancer interface {
	Next() *Target
	AddTarget(target *Target)
	RemoveTarget(url string)
	SetAlive(url string, alive bool)
}

func New(strategy string, targets []config.TargetConfig) Balancer {
	var t []*Target
	for _, tc := range targets {
		weight := tc.Weight
		if weight <= 0 {
			weight = 1
		}
		t = append(t, &Target{
			URL:    tc.URL,
			Weight: weight,
			Alive:  true,
		})
	}

	if strategy == "weighted-round-robin" {
		return NewWeightedRoundRobin(t)
	}

	return NewRoundRobin(t)
}

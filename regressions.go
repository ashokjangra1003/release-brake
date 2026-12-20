package main

import (
	"fmt"
	"sort"
)

type Input struct {
	Baseline  map[string]float64 `json:"baseline"`
	Canary    map[string]float64 `json:"canary"`
	Allowance float64            `json:"allowance"`
	Percent   float64            `json:"percent"`
}

// Regressions flags routes with a large latency regression after a canary release.
func Regressions(in Input) ([]string, error) {
	var zero []string
	if in.Allowance < 0 || in.Percent < 0 || len(in.Baseline) != len(in.Canary) {
		return zero, fmt.Errorf("check thresholds and route lists")
	}
	names := []string{}
	for k, b := range in.Baseline {
		c, ok := in.Canary[k]
		if !ok || b <= 0 || c < 0 || k == "" {
			return zero, fmt.Errorf("unmatched route or invalid latency %q", k)
		}
		delta := c - b
		if delta > in.Allowance && delta/b*100 > in.Percent {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	return names, nil
}

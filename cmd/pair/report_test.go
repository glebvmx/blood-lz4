package main

import (
	"math"
	"testing"
)

func TestPairedRatiosAndConfidenceRanks(t *testing.T) {
	result := caseResult{fixture: fixture{size: 1 << 20}}
	for i := uint64(1); i <= 30; i++ {
		result.pairs = append(result.pairs, observation{
			a: batch{elapsed: i * 100, iterations: 1}, b: batch{elapsed: 100, iterations: 1},
		})
	}
	got := summarize(result)
	const coverage = 1 - 2*22964087.0/(1<<30)
	if got.lowerRank != 10 || got.upperRank != 21 || math.Abs(got.coverage-coverage) > 1e-12 {
		t.Fatalf("interval %+v", got.interval)
	}
	if got.medianRatio != 15.5 || got.lower != 10 || got.upper != 21 {
		t.Fatalf("paired ratio and interval %+v", got)
	}
}

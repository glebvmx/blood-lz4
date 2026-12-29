package main

import (
	"math"
	"testing"
)

func TestMedianIntervalAndQuantiles(t *testing.T) {
	method := medianInterval(observations)
	// There are 22,964,087 outcomes with at most nine successes in 30 fair trials.
	const coverage = 1 - 2*22964087.0/(1<<30)
	if method.LowerRank != 10 || method.UpperRank != 21 || math.Abs(method.Coverage-coverage) > 1e-12 {
		t.Fatalf("unexpected interval method %+v", method)
	}
	values := make([]float64, observations)
	for i := range values {
		values[i] = float64(observations - i)
	}
	want := statistics{Median: 15.5, P95: 29, IQR: 14.5, CILower: 10, CIUpper: 21}
	if got := describe(values, method); got != want {
		t.Fatalf("statistics %+v, want %+v", got, want)
	}
}

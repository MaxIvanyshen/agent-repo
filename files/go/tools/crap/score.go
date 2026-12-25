package main

import "math"

const CrapThreshold = 30.0

func crapScore(complexity int, coverage float64) float64 {
	c := math.Min(math.Max(coverage, 0), 1)
	fc := float64(complexity)
	return fc*fc*(1-c)*(1-c)*(1-c) + fc
}

func coverageNeededFor(complexity int, threshold float64) (needed float64, ok bool) {
	fc := float64(complexity)
	if fc > threshold {
		return 0, false
	}
	ratio := (threshold - fc) / (fc * fc)
	return 1 - math.Cbrt(ratio), true
}

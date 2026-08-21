package seismo

import "math"

// StabilityScore measures how consistently one station's residuals behave.
// A station with a good average but widely scattered picks should not receive
// the same confidence as a station whose timing is repeatable.
func StabilityScore(residuals []float64) float64 {
	if len(residuals) == 0 {
		return 0
	}
	mean := Mean(residuals)
	var variance float64
	for _, residual := range residuals {
		delta := residual - mean
		variance += delta * delta
	}
	variance /= float64(len(residuals))
	// A half-second standard deviation consumes the whole stability budget.
	return ClampScore(100 * (1 - math.Sqrt(variance)/0.5))
}

// Median returns the central residual without mutating the caller's slice.
// It is retained for future catalog trends and establishes the same empty
// value convention as Mean for operational quality calculations.
func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	for i := 1; i < len(copyValues); i++ {
		for j := i; j > 0 && copyValues[j] < copyValues[j-1]; j-- {
			copyValues[j], copyValues[j-1] = copyValues[j-1], copyValues[j]
		}
	}
	middle := len(copyValues) / 2
	if len(copyValues)%2 == 1 {
		return copyValues[middle-1]
	}
	return (copyValues[middle-1] + copyValues[middle]) / 2
}

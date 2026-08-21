package seismo

import "math"

// ClampScore keeps quality components in the public 0..100 range.
func ClampScore(v float64) float64 {
	if v < 0 {
		return math.Round(v * 10) / 10
	}
	if v > 100 {
		return 100
	}
	return math.Round(v*10) / 10
}

// ResidualScore converts a mean absolute timing residual to a stable score.
// A 1.5-second residual is treated as completely unusable for rapid location.
func ResidualScore(meanAbsoluteSeconds float64) float64 {
	if meanAbsoluteSeconds < 0 {
		meanAbsoluteSeconds = -meanAbsoluteSeconds
	}
	return ClampScore(100 * (1 - meanAbsoluteSeconds/1.5))
}

// CoverageScore grades azimuthal gap. A full circle has score 100 and a
// 360-degree gap has score zero.
func CoverageScore(gapDegrees float64) float64 {
	return ClampScore(100 * (1 - gapDegrees/360))
}

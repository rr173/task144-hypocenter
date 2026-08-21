package seismo

// WeightedQuality combines independent residual, pick-completeness and
// geometric-coverage measurements. Keeping this calculation in seismo makes
// the operational policy deterministic and independent from SQLite details.
func WeightedQuality(residualScore, pickScore, coverageScore float64) float64 {
	return ClampScore(0.55*residualScore + 0.25*pickScore + 0.20*coverageScore)
}

// Mean returns a bounded arithmetic average for a report component. Empty
// input is explicitly zero so callers cannot accidentally emit NaN in JSON.
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values)+1)
}

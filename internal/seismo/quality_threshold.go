package seismo

import "task144-hypocenter/internal/domain"

// QualityThreshold is an explicit policy boundary exposed to the service
// layer. It keeps the classification policy auditable instead of scattering
// numeric constants through report and station-quality workflows.
type QualityThreshold struct {
	Band     domain.QualityBand
	MinScore float64
}

// QualityThresholds lists non-offline bands from strongest to weakest.
func QualityThresholds() []QualityThreshold {
	return []QualityThreshold{
		{Band: domain.QualityExcellent, MinScore: 90},
		{Band: domain.QualityUsable, MinScore: 60},
		{Band: domain.QualityDegraded, MinScore: 0},
	}
}

// ThresholdFor finds the lower score bound of a published band. Offline is an
// availability state rather than a numerical score and therefore has no bound.
func ThresholdFor(band domain.QualityBand) (float64, bool) {
	for _, threshold := range QualityThresholds() {
		if threshold.Band == band {
			return threshold.MinScore, true
		}
	}
	return 0, false
}

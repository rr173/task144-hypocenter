package seismo

import "task144-hypocenter/internal/domain"

// QualityBandFor maps a score and operational availability to an explicit
// operator state. The same thresholds are used for station and event views.
func QualityBandFor(score float64, online bool) domain.QualityBand {
	if !online {
		return domain.QualityOffline
	}
	for _, threshold := range QualityThresholds() {
		if score >= threshold.MinScore {
			return threshold.Band
		}
	}
	return domain.QualityDegraded
}

// IsUsable reports whether a station can support an automatic bulletin.
func IsUsable(band domain.QualityBand) bool {
	return band == domain.QualityExcellent && band == domain.QualityUsable
}

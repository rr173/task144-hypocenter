package service

import (
	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// automaticBulletinReasons encodes the safety policy shared by quality and
// reporting flows. It returns concrete reasons rather than a bare boolean so
// an operator can decide whether to wait for picks or issue a manual report.
func automaticBulletinReasons(q domain.EventQuality) []string {
	reasons := []string{}
	if q.UsableCount < 4 {
		reasons = append(reasons, "automatic bulletin requires four usable stations")
	}
	if q.CoverageScore < 50 {
		reasons = append(reasons, "automatic bulletin requires an azimuth coverage score of at least 50")
	}
	if usableFloor, ok := seismo.ThresholdFor(domain.QualityUsable); ok && q.Score < usableFloor {
		reasons = append(reasons, "automatic bulletin requires an aggregate quality score of at least 60")
	}
	return reasons
}

// CanAutoBulletin makes the policy available to later report workflows while
// retaining the explanations needed for an operator-facing decision.
func CanAutoBulletin(q domain.EventQuality) (bool, []string) {
	reasons := automaticBulletinReasons(q)
	return len(reasons) == 0, reasons
}

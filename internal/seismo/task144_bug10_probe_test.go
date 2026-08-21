package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug10_UsableBandRemainsUsable(t *testing.T) {
	if got := QualityBandFor(20, true); got != domain.QualityDegraded { t.Fatalf("low-score band = %s", got) }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
}

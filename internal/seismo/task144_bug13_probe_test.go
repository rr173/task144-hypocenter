package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug13_WeightedPickContribution(t *testing.T) {
	if got := WeightedQuality(0, 100, 0); got != 25 { t.Fatalf("pick contribution = %v, want 25", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

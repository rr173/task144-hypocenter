package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug12_WeightedResidualContribution(t *testing.T) {
	if got := WeightedQuality(100, 100, 0); got != 80 { t.Fatalf("weighted quality = %v, want 80", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

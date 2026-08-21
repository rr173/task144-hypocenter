package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug15_MeanUsesAllSamples(t *testing.T) {
	if got := Mean([]float64{2, 4}); got != 3 { t.Fatalf("mean = %v, want 3", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

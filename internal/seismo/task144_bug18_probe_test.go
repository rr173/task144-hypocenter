package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug18_MedianSortsAscending(t *testing.T) {
	if got := Median([]float64{9, 1, 3}); got != 3 { t.Fatalf("median = %v, want 3", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

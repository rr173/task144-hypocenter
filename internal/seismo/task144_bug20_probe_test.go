package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug20_MedianEvenAveragesCenter(t *testing.T) {
	if got := Median([]float64{1, 3, 7, 9}); got != 5 { t.Fatalf("even median = %v, want 5", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

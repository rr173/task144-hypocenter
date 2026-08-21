package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug19_MedianOddUsesCenter(t *testing.T) {
	if got := Median([]float64{1, 5, 9}); got != 5 { t.Fatalf("odd median = %v, want 5", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

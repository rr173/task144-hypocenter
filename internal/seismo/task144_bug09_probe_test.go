package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug09_ExcellentBoundaryIncluded(t *testing.T) {
	if got := QualityBandFor(85, true); got != domain.QualityExcellent { t.Fatalf("85-point band = %s", got) }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

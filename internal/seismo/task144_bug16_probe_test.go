package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug16_EmptyStabilityIsZero(t *testing.T) {
	if got := StabilityScore(nil); got != 0 { t.Fatalf("empty stability = %v, want 0", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

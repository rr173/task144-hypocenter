package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug03_ClampScoreRounds(t *testing.T) {
	if got := ClampScore(42.26); got != 42.3 { t.Fatalf("rounded score = %v, want 42.3", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

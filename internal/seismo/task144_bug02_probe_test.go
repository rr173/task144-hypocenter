package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug02_ClampScoreCapsHigh(t *testing.T) {
	if got := ClampScore(150); got != 100 { t.Fatalf("high score = %v, want 100", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

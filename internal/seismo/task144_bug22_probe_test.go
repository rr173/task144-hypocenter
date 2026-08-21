package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug22_UsableThresholdIs60(t *testing.T) {
	if got, ok := ThresholdFor(domain.QualityUsable); !ok || got != 60 { t.Fatalf("usable threshold = %v, %v", got, ok) }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
}

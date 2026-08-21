package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug04_ResidualTreatsNegativeAsAbsolute(t *testing.T) {
	if got := ResidualScore(-0.75); got != 50 { t.Fatalf("negative residual score = %v, want 50", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

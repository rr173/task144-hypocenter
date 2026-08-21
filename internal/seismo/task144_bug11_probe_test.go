package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug11_OnlyUsableBandsSupportBulletin(t *testing.T) {
	if !IsUsable(domain.QualityExcellent) { t.Fatal("excellent station must be usable") }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

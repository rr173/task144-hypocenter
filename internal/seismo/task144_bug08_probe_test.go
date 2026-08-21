package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug08_OfflineStationIsOffline(t *testing.T) {
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got, ok := ThresholdFor(domain.QualityExcellent); !ok || got != 85 { t.Fatalf("excellent threshold = %v, %v", got, ok) }
}

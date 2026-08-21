package seismo

import (
	"testing"
	"task144-hypocenter/internal/domain"
)

func TestBug23_ThresholdLookupMatchesBand(t *testing.T) {
	if got, ok := ThresholdFor(domain.QualityDegraded); !ok || got != 0 { t.Fatalf("degraded threshold = %v, %v", got, ok) }
	if got := ClampScore(150); got != 100 { t.Fatalf("score ceiling = %v", got) }
	if got := QualityBandFor(100, false); got != domain.QualityOffline { t.Fatalf("offline band = %s", got) }
}

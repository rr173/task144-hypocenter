package seismo

import "testing"

func TestBug28_AzimuthalGapUsesWraparound(t *testing.T) {
	if got := AzimuthalGapDeg([]float64{0, 90, 180}); got != 180 { t.Fatalf("gap = %v, want 180", got) }
	if got := TakeoffAngleDeg(0, 10); got != 90 { t.Fatalf("surface takeoff = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

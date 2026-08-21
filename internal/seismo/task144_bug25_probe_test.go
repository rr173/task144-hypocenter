package seismo

import "testing"

func TestBug25_AzimuthUsesCosineLatitude(t *testing.T) {
	if got := RoundTo(DistanceKm(30, 100, 31, 101), 1); got != 146.8 { t.Fatalf("diagonal distance = %v, want 146.8", got) }
	if got := TakeoffAngleDeg(0, 10); got != 90 { t.Fatalf("surface takeoff = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

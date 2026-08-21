package seismo

import "testing"

func TestBug24_GreatCircleUsesEarthRadius(t *testing.T) {
	if got := RoundTo(DistanceKm(0, 0, 0, 1), 1); got != 111.2 { t.Fatalf("one-degree distance = %v, want 111.2", got) }
	if got := TakeoffAngleDeg(0, 10); got != 90 { t.Fatalf("surface takeoff = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

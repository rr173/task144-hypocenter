package seismo

import "testing"

func TestBug30_TakeoffUsesHorizontalOverDepth(t *testing.T) {
	if got := RoundTo(TakeoffAngleDeg(10, 20), 1); got != 63.4 { t.Fatalf("takeoff = %v, want 63.4", got) }
	if got := RoundTo(DistanceKm(0, 0, 0, 1), 1); got != 111.2 { t.Fatalf("one-degree distance = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

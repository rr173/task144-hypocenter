package seismo

import "testing"

func TestBug29_RoundToRoundsHalfAway(t *testing.T) {
	if got := RoundTo(1.26, 1); got != 1.3 { t.Fatalf("rounding = %v, want 1.3", got) }
	if got := TakeoffAngleDeg(0, 10); got != 90 { t.Fatalf("surface takeoff = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

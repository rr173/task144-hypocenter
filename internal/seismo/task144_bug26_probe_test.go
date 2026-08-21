package seismo

import "testing"

func TestBug26_NegativeAzimuthWrapsFullCircle(t *testing.T) {
	if got := RoundTo(AzimuthDeg(0, 0, -1, -1), 1); got != 225 { t.Fatalf("southwest azimuth = %v, want 225", got) }
	if got := TakeoffAngleDeg(0, 10); got != 90 { t.Fatalf("surface takeoff = %v", got) }
	if got, ok := ChoosePrimaryMagnitude(map[string]MagResult{"Mw": {Type: "Mw", Value: 6.1, NStations: 1}}, 10); !ok || got != "Mw" { t.Fatalf("primary magnitude = %s, %v", got, ok) }
}

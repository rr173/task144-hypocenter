package seismo

import (
	"math"
	"testing"
)

func approxEq(a, b, tol float64) bool {
	return math.Abs(a-b) < tol
}

func TestHaversineAndAzimuth(t *testing.T) {
	// Beijing (39.9, 116.4) to Tianjin (39.1, 117.2): ~110 km.
	d := DistanceKm(39.9, 116.4, 39.1, 117.2)
	if !approxEq(d, 110, 15) {
		t.Fatalf("distance: got %.2f, want ~110", d)
	}
	az := AzimuthDeg(39.9, 116.4, 39.1, 117.2)
	// Tianjin is SSE of Beijing: azimuth ~157°.
	if !approxEq(az, 157, 20) {
		t.Fatalf("azimuth: got %.2f, want ~157", az)
	}
}

func TestAzimuthalGap(t *testing.T) {
	// Three stations 120° apart → max gap 120°.
	gap := AzimuthalGapDeg([]float64{0, 120, 240})
	if !approxEq(gap, 120, 1) {
		t.Fatalf("gap: got %.2f, want 120", gap)
	}
	// Two stations clustered: gap ~350°.
	gap2 := AzimuthalGapDeg([]float64{10, 20})
	if !approxEq(gap2, 350, 1) {
		t.Fatalf("gap2: got %.2f, want 350", gap2)
	}
	// Empty → 360.
	if AzimuthalGapDeg(nil) != 360 {
		t.Fatalf("empty gap: got %.1f, want 360", AzimuthalGapDeg(nil))
	}
}

func TestTravelTimeMonotonic(t *testing.T) {
	m := LayeredModel{Layers: []LayerEntry{
		{TopDepthKm: 0, Vp: 6.0, Vs: 3.5},
		{TopDepthKm: 20, Vp: 6.5, Vs: 3.7},
	}}
	tP := m.TravelTimeP(10, 50)
	// A 50km-horizontal, 10km-deep event: path ~51 km at ~6 km/s → ~8.5 s.
	if tP <= 0 || tP > 12 {
		t.Fatalf("P travel time: got %.3f, want (0,12]", tP)
	}
	// S slower than P for the same geometry.
	tS := m.TravelTimeS(10, 50)
	if tS <= tP {
		t.Fatalf("S travel time %.3f should exceed P %.3f", tS, tP)
	}
	// Farther station → longer travel time.
	tPfar := m.TravelTimeP(10, 200)
	if tPfar <= tP {
		t.Fatalf("farther station should have longer P: %.3f vs %.3f", tPfar, tP)
	}
}

func TestRoundTo(t *testing.T) {
	if r := RoundTo(1.23456, 2); !approxEq(r, 1.23, 1e-9) {
		t.Fatalf("round 2 decimals: got %v", r)
	}
	if r := RoundTo(1.5, 0); !approxEq(r, 2, 1e-9) {
		t.Fatalf("round 0 decimals (half up): got %v", r)
	}
}

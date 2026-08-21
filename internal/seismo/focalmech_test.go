package seismo

import (
	"testing"
)

func TestSolveFocalMechanismMinPolarities(t *testing.T) {
	// Fewer than 8 polarities → no definitive solution.
	obs := []PolarityObs{
		{StationCode: "S01", TakeoffDeg: 30, AzimuthDeg: 0, Motion: 1},
		{StationCode: "S02", TakeoffDeg: 40, AzimuthDeg: 90, Motion: -1},
		{StationCode: "S03", TakeoffDeg: 50, AzimuthDeg: 180, Motion: 1},
	}
	_, ok := SolveFocalMechanism(obs, 8)
	if ok {
		t.Fatalf("expected failure with <8 polarities")
	}
}

func TestSolveFocalMechanismConsistency(t *testing.T) {
	// Eight polarities at varied azimuths; the solver should find a solution
	// where most are consistent and strike/dip/rake are in valid ranges.
	obs := []PolarityObs{
		{StationCode: "S01", TakeoffDeg: 30, AzimuthDeg: 0, Motion: 1},
		{StationCode: "S02", TakeoffDeg: 35, AzimuthDeg: 45, Motion: 1},
		{StationCode: "S03", TakeoffDeg: 40, AzimuthDeg: 90, Motion: -1},
		{StationCode: "S04", TakeoffDeg: 45, AzimuthDeg: 135, Motion: -1},
		{StationCode: "S05", TakeoffDeg: 50, AzimuthDeg: 180, Motion: 1},
		{StationCode: "S06", TakeoffDeg: 55, AzimuthDeg: 225, Motion: 1},
		{StationCode: "S07", TakeoffDeg: 60, AzimuthDeg: 270, Motion: -1},
		{StationCode: "S08", TakeoffDeg: 65, AzimuthDeg: 315, Motion: -1},
	}
	sol, ok := SolveFocalMechanism(obs, 8)
	if !ok {
		t.Fatalf("expected a solution")
	}
	if sol.Strike < 0 || sol.Strike >= 360 {
		t.Fatalf("strike out of range: %.1f", sol.Strike)
	}
	if sol.Dip < 0 || sol.Dip > 90 {
		t.Fatalf("dip out of range: %.1f", sol.Dip)
	}
	if sol.Rake < -180 || sol.Rake >= 180 {
		t.Fatalf("rake out of range: %.1f", sol.Rake)
	}
	if sol.NPolarity != 8 {
		t.Fatalf("NPolarity: got %d", sol.NPolarity)
	}
	if sol.NConsistent < 4 {
		t.Fatalf("too few consistent: %d", sol.NConsistent)
	}
	// Stress axes should be populated (T/B/P).
	if sol.TAzimuth < 0 || sol.TAzimuth >= 360 {
		t.Fatalf("T axis azimuth out of range: %.1f", sol.TAzimuth)
	}
}

func TestRadiationSignSymmetric(t *testing.T) {
	// For a vertical strike-slip (dip=90, rake=0), the four quadrants
	// alternate in polarity. Stations 90° apart (adjacent quadrants) should
	// have opposite signs; stations 180° apart (same quadrant pair) the same.
	s1 := radiationSign(0, 90, 0, 45, 90)  // NE
	s2 := radiationSign(0, 90, 0, 135, 90) // SE (adjacent quadrant)
	if s1 == 0 || s2 == 0 {
		t.Fatalf("expected non-zero radiation signs")
	}
	if s1 == s2 {
		t.Fatalf("adjacent quadrants should have opposite signs: %d vs %d", s1, s2)
	}
	s3 := radiationSign(0, 90, 0, 225, 90) // SW (180° from NE → same quadrant pair)
	if s1 != s3 {
		t.Fatalf("opposite-quadrant (180° apart) stations should share sign: %d vs %d", s1, s3)
	}
}

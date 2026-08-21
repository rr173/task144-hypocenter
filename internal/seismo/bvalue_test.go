package seismo

import (
	"testing"
)

func TestBValueMaximumLikelihood(t *testing.T) {
	// Synthetic Gutenberg-Richter: N(>=M) = 10^(a - b*M), b=1.0, a=3.0.
	// Generate magnitudes 1..100 with b=1.
	var mags []float64
	for i := 1; i <= 100; i++ {
		mags = append(mags, 2.0+0.01*float64(i%10))
	}
	br, ok := BValueMaximumLikelihood(mags, 5)
	if !ok {
		t.Fatalf("expected b-value, got none")
	}
	if br.Method != "ml" {
		t.Fatalf("method: got %s", br.Method)
	}
	if br.N != len(mags) {
		t.Fatalf("N: got %d", br.N)
	}
	if br.B <= 0 {
		t.Fatalf("b should be positive: %v", br.B)
	}
}

func TestBValueInsufficientSamples(t *testing.T) {
	if _, ok := BValueMaximumLikelihood([]float64{2.0, 2.5}, 5); ok {
		t.Fatalf("expected failure with <5 samples")
	}
}

func TestBValueLeastSquares(t *testing.T) {
	mags := []float64{2.0, 2.0, 2.5, 3.0, 3.0, 3.5, 4.0}
	br, ok := BValueLeastSquares(mags, 5)
	if !ok {
		t.Fatalf("expected ls b-value")
	}
	if br.Method != "ls" {
		t.Fatalf("method: got %s", br.Method)
	}
	if br.B <= 0 {
		t.Fatalf("b should be positive: %v", br.B)
	}
}

func TestIdentifyAftershocks(t *testing.T) {
	main := AftershockInput{
		MainshockLat: 30.0, MainshockLon: 103.0, MainshockMag: 5.0, MainshockEpoch: 1000,
		WindowDays: 30, RadiusKm: 100, MagOffset: 1.0,
		Candidates: []AftershockCandidate{
			{ID: 1, Lat: 30.05, Lon: 103.05, Mag: 3.5, Epoch: 1100}, // qualifies
			{ID: 2, Lat: 30.10, Lon: 103.10, Mag: 4.0, Epoch: 1200}, // qualifies
			{ID: 3, Lat: 31.0, Lon: 104.0, Mag: 3.0, Epoch: 1300},   // too far (dist > 100km)
			{ID: 4, Lat: 30.02, Lon: 103.02, Mag: 5.2, Epoch: 1400}, // mag >= mainshock, excluded
			{ID: 5, Lat: 30.03, Lon: 103.03, Mag: 2.0, Epoch: 3000000}, // out of time window
		},
	}
	res := IdentifyAftershocks(main, 5)
	if len(res.AftershockIDs) != 2 {
		t.Fatalf("aftershock count: got %d, want 2 (ids=%v)", len(res.AftershockIDs), res.AftershockIDs)
	}
	if res.SeqType != "isolated" {
		t.Fatalf("seq type: got %s, want isolated", res.SeqType)
	}
}

func TestIdentifyAftershocksSwarmClassification(t *testing.T) {
	// Six aftershocks near the mainshock magnitude → swarm (diff < 0.7).
	main := AftershockInput{
		MainshockLat: 30.0, MainshockLon: 103.0, MainshockMag: 4.0, MainshockEpoch: 1000,
		WindowDays: 30, RadiusKm: 100, MagOffset: 0.5,
	}
	for i := 0; i < 6; i++ {
		main.Candidates = append(main.Candidates, AftershockCandidate{
			ID: i + 1, Lat: 30.0 + 0.01*float64(i), Lon: 103.0, Mag: 3.7, Epoch: 1100 + float64(i)*100,
		})
	}
	res := IdentifyAftershocks(main, 5)
	if len(res.AftershockIDs) != 6 {
		t.Fatalf("count: got %d", len(res.AftershockIDs))
	}
	if res.SeqType != "swarm" {
		t.Fatalf("seq type: got %s, want swarm", res.SeqType)
	}
}

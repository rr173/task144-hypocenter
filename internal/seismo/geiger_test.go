package seismo

import (
	"testing"

	"task144-hypocenter/internal/domain"
)

func TestLocateRecoversSource(t *testing.T) {
	// Synthetic event at (30.10, 103.10), depth 12 km, 5 stations around it.
	m := LayeredModel{Layers: []LayerEntry{
		{TopDepthKm: 0, Vp: 6.0, Vs: 3.5},
		{TopDepthKm: 20, Vp: 6.5, Vs: 3.7},
		{TopDepthKm: 35, Vp: 8.0, Vs: 4.6},
	}}
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := []struct {
		code string
		lat  float64
		lon  float64
	}{
		{"S01", 30.30, 103.10},
		{"S02", 29.90, 103.10},
		{"S03", 30.10, 103.35},
		{"S04", 30.10, 102.85},
		{"S05", 30.25, 103.30},
	}
	// Build P + S arrivals consistent with a straight-ray travel time.
	const originEpoch = 1737000000 // arbitrary
	var arrivals []ArrivalObs
	for i, s := range stations {
		dlat := (s.lat - srcLat) * 111.0
		dlon := (s.lon - srcLon) * 111.0
		dist := approxSqrt(dlat*dlat + dlon*dlon)
		pT := m.TravelTimeP(srcDepth, dist)
		sT := m.TravelTimeS(srcDepth, dist)
		motion := domain.MotionUp
		if i%2 == 1 {
			motion = domain.MotionDown
		}
		arrivals = append(arrivals,
			ArrivalObs{StationLat: s.lat, StationLon: s.lon, StationCode: s.code,
				Phase: domain.PhaseP, ArrivalEpoch: originEpoch + pT, FirstMotion: motion},
			ArrivalObs{StationLat: s.lat, StationLon: s.lon, StationCode: s.code,
				Phase: domain.PhaseS, ArrivalEpoch: originEpoch + sT, FirstMotion: domain.MotionNone},
		)
	}
	out := Locate(LocateInput{Model: m, Arrivals: arrivals, MaxIter: 30})
	if out.NStations < 4 {
		t.Fatalf("NStations: got %d, want >=4", out.NStations)
	}
	if out.Gap > 270 {
		t.Fatalf("gap too large: %.1f", out.Gap)
	}
	if absDiffF(out.Lat, srcLat) > 0.3 || absDiffF(out.Lon, srcLon) > 0.3 {
		t.Fatalf("epicentre drifted: got (%.4f,%.4f) want near (%.2f,%.2f)", out.Lat, out.Lon, srcLat, srcLon)
	}
	if out.RMS > 2.0 {
		t.Fatalf("rms too high: %.3f", out.RMS)
	}
}

func TestLocateInsufficientStations(t *testing.T) {
	m := LayeredModel{Layers: []LayerEntry{{TopDepthKm: 0, Vp: 6.0, Vs: 3.5}}}
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := []struct {
		code string
		lat  float64
		lon  float64
	}{{"S01", 30.30, 103.10}, {"S02", 29.90, 103.10}, {"S03", 30.10, 103.35}}
	const originEpoch = 1737000000
	var arrivals []ArrivalObs
	for _, s := range stations {
		dlat := (s.lat - srcLat) * 111.0
		dlon := (s.lon - srcLon) * 111.0
		dist := approxSqrt(dlat*dlat + dlon*dlon)
		arrivals = append(arrivals,
			ArrivalObs{StationLat: s.lat, StationLon: s.lon, StationCode: s.code,
				Phase: domain.PhaseP, ArrivalEpoch: originEpoch + m.TravelTimeP(srcDepth, dist)},
			ArrivalObs{StationLat: s.lat, StationLon: s.lon, StationCode: s.code,
				Phase: domain.PhaseS, ArrivalEpoch: originEpoch + m.TravelTimeS(srcDepth, dist)},
		)
	}
	out := Locate(LocateInput{Model: m, Arrivals: arrivals, MaxIter: 20})
	if out.NStations >= 4 {
		t.Fatalf("expected <4 stations, got %d", out.NStations)
	}
}

func TestComputeMagnitudesSelectsPrimary(t *testing.T) {
	mi := MagnitudeInput{
		DepthKm: 12,
		Stations: []MagStation{
			{Code: "S01", DistanceKm: 22, AmplitudeMM: 0.5, PeriodS: 0.5, BodyAmpUm: 100, SurfAmpUm: 50},
			{Code: "S02", DistanceKm: 22, AmplitudeMM: 0.6, PeriodS: 0.5, BodyAmpUm: 100, SurfAmpUm: 50},
			{Code: "S03", DistanceKm: 25, AmplitudeMM: 0.5, PeriodS: 0.5, BodyAmpUm: 100, SurfAmpUm: 50},
		},
	}
	results, primary, ok := ComputeMagnitudes(mi, 1e6, 0.2)
	if !ok {
		t.Fatalf("expected a primary magnitude, got none; results=%v", results)
	}
	if primary == "" {
		t.Fatalf("expected non-empty primary type; results=%v", results)
	}
	if _, has := results[primary]; !has {
		t.Fatalf("primary %s not in results %v", primary, results)
	}
	// Mw should be present given fault geometry.
	if _, has := results["Mw"]; !has {
		t.Fatalf("Mw not computed; results=%v", results)
	}
}

// approxSqrt is a tiny Newton sqrt helper for test data (no extra import).
func approxSqrt(v float64) float64 {
	if v <= 0 {
		return 0
	}
	g := v
	for i := 0; i < 40; i++ {
		g = 0.5 * (g + v/g)
	}
	return g
}

func absDiffF(a, b float64) float64 {
	if a < b {
		return b - a
	}
	return a - b
}

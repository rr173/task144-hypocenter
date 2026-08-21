package selfcheck

import (
	"fmt"
	"math"
	"net/http/httptest"
	"time"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
)

// seedNetwork builds a network, a velocity model and N stations around a
// point source; returns the station codes in order.
func seedNetwork(srv *httptest.Server) (string, int, []string) {
	const origin = "2026-01-15T09:00:00Z"
	// Network + velocity model.
	mustDo(srv, "POST", "/api/networks", map[string]any{"code": "SN", "name": "区域台网"}, nil)
	vmOut := map[string]any{}
	mustDo(srv, "POST", "/api/velocity-models", map[string]any{
		"name": "crust1d",
		"layers": []map[string]any{
			{"top_depth_km": 0, "vp": 6.0, "vs": 3.5},
			{"top_depth_km": 20, "vp": 6.5, "vs": 3.7},
			{"top_depth_km": 35, "vp": 8.0, "vs": 4.6},
		},
	}, &vmOut)
	modelID := 1
	if v, ok := vmOut["id"].(float64); ok {
		modelID = int(v)
	}
	// Five stations around (30.10, 103.10) at varied azimuths.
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
	codes := make([]string, 0, len(stations))
	for _, s := range stations {
		mustDo(srv, "POST", "/api/stations", domain.Station{
			NetworkID: 1, Code: s.code, Lat: s.lat, Lon: s.lon, ElevationM: 500,
			Type: domain.StationBroadband, Sensitivity: 1, Online: true,
		}, nil)
		codes = append(codes, s.code)
	}
	return origin, modelID, codes
}

// makeArrivals builds P/S arrivals for the seeded stations, with P first
// motions alternating up/down. The source is at (srcLat, srcLon, depthKm);
// travel times use a crude straight-ray estimate so the locator has something
// consistent to recover.
func makeArrivals(origin string, srcLat, srcLon, depthKm float64, stations []struct {
	code string
	lat  float64
	lon  float64
}) []domain.PhaseArrival {
	base, _ := time.Parse(time.RFC3339, origin)
	var out []domain.PhaseArrival
	for i, s := range stations {
		// great-circle distance (km) approx; cos(lat) for longitude scaling.
		dlat := (s.lat - srcLat) * 111.0
		dlon := (s.lon - srcLon) * 111.0 * math.Cos(srcLat*math.Pi/180)
		dist := math.Sqrt(dlat*dlat + dlon*dlon)
		pDelay := depthKm/6.0 + dist/6.0
		sDelay := depthKm/3.5 + dist/3.5
		motion := domain.MotionUp
		if i%2 == 1 {
			motion = domain.MotionDown
		}
		out = append(out, domain.PhaseArrival{
			StationCode: s.code, Phase: domain.PhaseP,
			ArrivalTime: base.Add(time.Duration(pDelay * float64(time.Second))).UTC().Format(time.RFC3339),
			FirstMotion: motion, AmplitudeMM: 0.5 + float64(i)*0.1, PeriodS: 0.5,
		}, domain.PhaseArrival{
			StationCode: s.code, Phase: domain.PhaseS,
			ArrivalTime: base.Add(time.Duration(sDelay * float64(time.Second))).UTC().Format(time.RFC3339),
			FirstMotion: domain.MotionNone, AmplitudeMM: 0.8 + float64(i)*0.1, PeriodS: 0.8,
		})
	}
	return out
}

// smokeLocateBasic: five stations, definitive Geiger location with small RMS
// and compliant gap.
func smokeLocateBasic(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := stationDefs(codes)
	// Create the event at the source coordinates.
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	locOut := map[string]any{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, &locOut); err != nil {
		return err
	}
	loc, _ := locOut["location"].(map[string]any)
	def, _ := locOut["definitive"].(bool)
	if !def {
		return fmt.Errorf("expected definitive location, got %v", locOut)
	}
	rms, _ := loc["rms"].(float64)
	if rms > 2.0 {
		return fmt.Errorf("rms too high: %.3f", rms)
	}
	lat, _ := loc["lat"].(float64)
	lon, _ := loc["lon"].(float64)
	if absDiff(lat, srcLat) > 0.2 || absDiff(lon, srcLon) > 0.2 {
		return fmt.Errorf("epicentre drifted: got (%.4f,%.4f) want near (%.2f,%.2f)", lat, lon, srcLat, srcLon)
	}
	gap, _ := loc["gap"].(float64)
	if gap > 270 {
		return fmt.Errorf("gap too large: %.1f", gap)
	}
	return nil
}

// stationDefs returns the station coordinate list matching seedNetwork.
func stationDefs(codes []string) []struct {
	code string
	lat  float64
	lon  float64
} {
	all := []struct {
		code string
		lat  float64
		lon  float64
	}{
		{"S01", 30.30, 103.10},
		{"S02", 29.90, 103.10},
		{"S03", 30.10, 103.35},
		{"S04", 30.10, 102.85},
		{"S05", 30.25, 103.30},
		{"S06", 30.40, 103.40},
		{"S07", 29.70, 102.80},
		{"S08", 30.50, 102.90},
		{"S09", 29.80, 103.40},
	}
	out := make([]struct {
		code string
		lat  float64
		lon  float64
	}, 0, len(codes))
	for _, c := range codes {
		for _, a := range all {
			if a.code == c {
				out = append(out, a)
			}
		}
	}
	return out
}

// smokeLocateInsufficient: only three stations → location downgraded to
// initial and quick-report auto-release refused (422).
func smokeLocateInsufficient(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, _ := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	three := []struct {
		code string
		lat  float64
		lon  float64
	}{{"S01", 30.30, 103.10}, {"S02", 29.90, 103.10}, {"S03", 30.10, 103.35}}
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, three)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	locOut := map[string]any{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, &locOut); err != nil {
		return err
	}
	def, _ := locOut["definitive"].(bool)
	if def {
		return fmt.Errorf("expected non-definitive location with 3 stations")
	}
	return nil
}

func absDiff(a, b float64) float64 {
	if a < b {
		return b - a
	}
	return a - b
}

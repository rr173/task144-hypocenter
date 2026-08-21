package selfcheck

import (
	"fmt"
	"net/http/httptest"
	"strings"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
)

// smokeFrontend: the embedded page is served at / and contains the page title.
func smokeFrontend(srv *httptest.Server, clk *clock.Fake) error {
	code, body, err := doJSON(srv, "GET", "/", nil)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("GET /: want 200, got %d", code)
	}
	if !strings.Contains(string(body), "地震台网") {
		return fmt.Errorf("frontend page not rendered (no title marker)")
	}
	return nil
}

// smokeRestartRecovery seeds a full event (with location + magnitude), closes
// the store to simulate a crash, reopens the same file, runs reconcile, and
// asserts the recomputed location matches the stored one (drift below the
// threshold, no reconcile-mismatch alarm for that event).
func smokeRestartRecovery(dbPath string, clk *clock.Fake) error {
	srv, st, err := restartServer(dbPath, clk)
	if err != nil {
		return err
	}
	defer srv.Close()
	origin, modelID, codes := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := stationDefs(codes)
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	locOut := map[string]any{}
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, &locOut)
	loc, _ := locOut["location"].(map[string]any)
	storedLat, _ := loc["lat"].(float64)
	storedLon, _ := loc["lon"].(float64)

	// Close the store to simulate a crash.
	if err := st.Close(); err != nil {
		return err
	}
	srv.Close()

	// Reopen the same file.
	srv2, st2, err := restartServer(dbPath, clk)
	if err != nil {
		return err
	}
	defer srv2.Close()
	defer st2.Close()

	// Run reconcile (restart recovery).
	rec := map[string]any{}
	if err := mustDo(srv2, "POST", "/api/reconcile", nil, &rec); err != nil {
		return err
	}
	checked, _ := rec["checked"].(float64)
	if checked < 1 {
		return fmt.Errorf("reconcile checked no events")
	}
	// The recomputed location must match the stored one (drift < threshold).
	loc2 := domain.LocationResult{}
	mustDo(srv2, "GET", fmt.Sprintf("/api/events/%d/location", evOut.ID), nil, &loc2)
	if absDiff(loc2.Lat, storedLat) > 0.3 || absDiff(loc2.Lon, storedLon) > 0.3 {
		return fmt.Errorf("after restart location drifted: (%.4f,%.4f) vs stored (%.4f,%.4f)", loc2.Lat, loc2.Lon, storedLat, storedLon)
	}
	// No reconcile-mismatch alarm should be present for this event.
	alarms := []domain.Alarm{}
	mustDo(srv2, "GET", fmt.Sprintf("/api/alarms?event_id=%d", evOut.ID), nil, &alarms)
	for _, a := range alarms {
		if a.Type == domain.AlarmReconcileMismatch {
			return fmt.Errorf("unexpected reconcile-mismatch alarm after clean restart")
		}
	}
	return nil
}

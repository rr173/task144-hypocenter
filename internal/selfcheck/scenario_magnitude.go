package selfcheck

import (
	"fmt"
	"net/http/httptest"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
)

// smokeMagnitudeFlow: computes ML/mb/Ms/Mw, asserts a primary is chosen and
// the event status advances to magnitude_set.
func smokeMagnitudeFlow(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := stationDefs(codes)
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, nil)
	magOut := map[string]any{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", evOut.ID), map[string]any{
		"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.2, "body_amp_um": 100, "surf_amp_um": 50,
	}, &magOut); err != nil {
		return err
	}
	pt, _ := magOut["primary_type"].(string)
	if pt == "" {
		return fmt.Errorf("no primary magnitude chosen: magOut=%v", magOut)
	}
	ev := domain.SeismicEvent{}
	mustDo(srv, "GET", fmt.Sprintf("/api/events/%d", evOut.ID), nil, &ev)
	if ev.Status != domain.EventMagnitudeSet {
		return fmt.Errorf("expected magnitude_set, got %s", ev.Status)
	}
	return nil
}

// smokeQuickReportAutoRevise: generates an auto-released report, then revises
// the magnitude by >= 0.3 to trigger a correction.
func smokeQuickReportAutoRevise(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := stationDefs(codes)
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", evOut.ID), map[string]any{
		"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.2, "body_amp_um": 100, "surf_amp_um": 50,
	}, nil)
	qr := domain.QuickReport{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/quick-report", evOut.ID), nil, &qr); err != nil {
		return err
	}
	if qr.Status != domain.ReportAutoReleased {
		return fmt.Errorf("expected auto_released, got %s", qr.Status)
	}
	// Revise the magnitude upward by >= 0.3.
	rev := domain.QuickReport{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/quick-report/revise", evOut.ID), map[string]any{
		"origin_time": origin, "lat": 30.105, "lon": 103.095, "depth_km": srcDepth, "mag": 5.5,
	}, &rev); err != nil {
		return err
	}
	if rev.ReleaseKind != domain.ReleaseCorrect {
		return fmt.Errorf("expected correction, got %s", rev.ReleaseKind)
	}
	return nil
}

// smokeFocalMechanism: ≥8 clear polarities produce a computed mechanism.
func smokeFocalMechanism(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, _ := seedNetwork(srv)
	// Add extra stations so we get ≥8 P first motions.
	extra := []struct {
		code string
		lat  float64
		lon  float64
	}{
		{"S06", 30.40, 103.40},
		{"S07", 29.70, 102.80},
		{"S08", 30.50, 102.90},
		{"S09", 29.80, 103.40},
	}
	for _, s := range extra {
		mustDo(srv, "POST", "/api/stations", domain.Station{
			NetworkID: 1, Code: s.code, Lat: s.lat, Lon: s.lon, ElevationM: 500,
			Type: domain.StationBroadband, Sensitivity: 1, Online: true,
		}, nil)
	}
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	allCodes := []string{"S01", "S02", "S03", "S04", "S05", "S06", "S07", "S08", "S09"}
	stations := stationDefs(allCodes)
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", evOut.ID), map[string]any{
		"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.2, "body_amp_um": 100, "surf_amp_um": 50,
	}, nil)
	fm := domain.FocalMechanism{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/focal-mechanism", evOut.ID), map[string]any{
		"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.2,
	}, &fm); err != nil {
		return err
	}
	if fm.NPolarity < 8 {
		return fmt.Errorf("expected >=8 polarities, got %d", fm.NPolarity)
	}
	if fm.Strike < 0 || fm.Strike >= 360 {
		return fmt.Errorf("strike out of range: %.1f", fm.Strike)
	}
	// Review: accept.
	fm2 := domain.FocalMechanism{}
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/focal-mechanism/review", evOut.ID), map[string]any{"accept": true}, &fm2)
	if fm2.Status != domain.MechAccepted {
		return fmt.Errorf("expected accepted, got %s", fm2.Status)
	}
	return nil
}

// smokeAftershockSequence: mainshock + a few aftershocks → sequence + b-value.
func smokeAftershockSequence(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	srcLat, srcLon, srcDepth := 30.10, 103.10, 12.0
	stations := stationDefs(codes)
	evOut := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{
		"origin_time": origin, "lat": srcLat, "lon": srcLon, "depth_km": srcDepth,
	}, &evOut)
	arrivals := makeArrivals(origin, srcLat, srcLon, srcDepth, stations)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", evOut.ID), map[string]any{"arrivals": arrivals}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", evOut.ID), map[string]any{"model_id": modelID}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", evOut.ID), map[string]any{
		"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.5, "body_amp_um": 100, "surf_amp_um": 50,
	}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/quick-report", evOut.ID), nil, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/finalize", evOut.ID), nil, nil)
	// Register 6 aftershocks with full arrivals/locate/magnitude so each has a
	// real PrimaryMag smaller than the mainshock's.
	for i := 0; i < 6; i++ {
		ot := fmt.Sprintf("2026-01-%dT09:00:00Z", 16+i)
		aLat := srcLat + 0.01*float64(i)
		ae := domain.SeismicEvent{}
		mustDo(srv, "POST", "/api/events", map[string]any{
			"origin_time": ot, "lat": aLat, "lon": srcLon, "depth_km": 10,
		}, &ae)
		arr := makeArrivals(ot, aLat, srcLon, 10, stations)
		mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", ae.ID), map[string]any{"arrivals": arr}, nil)
		mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", ae.ID), map[string]any{"model_id": modelID}, nil)
		mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", ae.ID), map[string]any{
			"model_id": modelID, "fault_area_m2": 1e5, "slip_m": 0.05, "body_amp_um": 20, "surf_amp_um": 10,
		}, nil)
	}
	seq := domain.AftershockSequence{}
	if err := mustDo(srv, "POST", "/api/sequences", map[string]any{
		"mainshock_id": evOut.ID, "window_days": 30, "radius_km": 100, "mag_offset": 0,
	}, &seq); err != nil {
		return err
	}
	if len(seq.AftershockIDs) < 3 {
		return fmt.Errorf("expected >=3 aftershocks, got %d", len(seq.AftershockIDs))
	}
	return nil
}

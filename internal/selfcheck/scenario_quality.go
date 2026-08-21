package selfcheck

import (
	"fmt"
	"net/http/httptest"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
)

// smokeQualityAssessment verifies that persisted residuals feed a durable
// station-quality snapshot through the public HTTP contract.
func smokeQualityAssessment(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	stations := stationDefs(codes)
	event := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{"origin_time": origin, "lat": 30.10, "lon": 103.10, "depth_km": 12}, &event)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", event.ID), map[string]any{"arrivals": makeArrivals(origin, 30.10, 103.10, 12, stations)}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", event.ID), map[string]any{"model_id": modelID}, nil)
	quality := domain.EventQuality{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/quality", event.ID), nil, &quality); err != nil {
		return err
	}
	if quality.StationCount != len(codes) || quality.UsableCount == 0 || quality.Score <= 0 {
		return fmt.Errorf("unexpected quality assessment: %+v", quality)
	}
	persisted := domain.EventQuality{}
	if err := mustDo(srv, "GET", fmt.Sprintf("/api/events/%d/quality", event.ID), nil, &persisted); err != nil {
		return err
	}
	if len(persisted.Stations) != len(quality.Stations) || persisted.AssessedAt == "" {
		return fmt.Errorf("quality snapshot did not persist: %+v", persisted)
	}
	return nil
}

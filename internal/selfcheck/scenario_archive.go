package selfcheck

import (
	"fmt"
	"net/http/httptest"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
)

// smokeArchiveRestore proves that a finalized catalog entry can be hidden and
// returned without losing the lifecycle state recorded before archival.
func smokeArchiveRestore(srv *httptest.Server, clk *clock.Fake) error {
	origin, modelID, codes := seedNetwork(srv)
	stations := stationDefs(codes)
	event := domain.SeismicEvent{}
	mustDo(srv, "POST", "/api/events", map[string]any{"origin_time": origin, "lat": 30.10, "lon": 103.10, "depth_km": 12}, &event)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/arrivals", event.ID), map[string]any{"arrivals": makeArrivals(origin, 30.10, 103.10, 12, stations)}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/locate", event.ID), map[string]any{"model_id": modelID}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/magnitude", event.ID), map[string]any{"model_id": modelID, "fault_area_m2": 1e6, "slip_m": 0.2, "body_amp_um": 100, "surf_amp_um": 50}, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/quick-report", event.ID), nil, nil)
	mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/finalize", event.ID), nil, nil)
	record := domain.ArchiveRecord{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/archive", event.ID), map[string]string{"reason": "catalog retention review"}, &record); err != nil {
		return err
	}
	if record.PriorStatus != domain.EventFinalized {
		return fmt.Errorf("archive stored wrong prior status: %+v", record)
	}
	restored := domain.SeismicEvent{}
	if err := mustDo(srv, "POST", fmt.Sprintf("/api/events/%d/restore", event.ID), nil, &restored); err != nil {
		return err
	}
	if restored.Status != domain.EventFinalized {
		return fmt.Errorf("restore did not return finalized status: %+v", restored)
	}
	return nil
}

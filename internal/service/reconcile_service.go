package service

import (
	"context"
	"errors"
	"fmt"
	"math"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// FinalizeEvent transitions an event to finalized. Requires the event to have
// been reviewed (a quick report exists). After finalization the event may
// only be revised (not re-located from scratch).
func (s *Services) FinalizeEvent(ctx context.Context, eventID int) (domain.SeismicEvent, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var e domain.SeismicEvent
	err := s.st.InTx(func(tx *sqlTx) error {
		ev, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		if ev.Status == domain.EventFinalized || ev.Status == domain.EventArchived {
			return domain.ErrAlreadyFinalized
		}
		// Must have a quick report (i.e. reviewed path).
		qr, err := s.st.LatestQuickReport(tx, eventID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrNotReviewed
			}
			return err
		}
		_ = qr
		if err := s.st.SetEventStatus(tx, eventID, domain.EventFinalized); err != nil {
			return err
		}
		e, _ = s.st.GetEvent(tx, eventID)
		return nil
	})
	return e, err
}

// ReconcileResult summarises a reconcile pass.
type ReconcileResult struct {
	Checked     int `json:"checked"`
	Mismatched  int `json:"mismatched"`
	AlarmsAdded int `json:"alarms_added"`
}

// Reconcile recomputes the location for every non-archived event from its
// persisted arrivals + velocity model, and compares with the stored
// location_result. Drift beyond the threshold raises an
// AlarmReconcileMismatch (without overwriting the stored human result). Returns
// counts. This is the restart-recovery entry point called by main on startup.
func (s *Services) Reconcile() *ReconcileHandle { return &ReconcileHandle{svc: s} }

// ReconcileHandle exposes ReconcileAll for main.
type ReconcileHandle struct{ svc *Services }

// ReconcileAll runs the reconcile pass and returns the summary.
func (h *ReconcileHandle) ReconcileAll(ctx context.Context) (ReconcileResult, error) {
	res := ReconcileResult{}
	err := h.svc.st.InTx(func(tx *sqlTx) error {
		ids, err := h.svc.st.ListEventIDs(tx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			ev, err := h.svc.st.GetEvent(tx, id)
			if err != nil {
				continue
			}
			if ev.Status == domain.EventArchived {
				continue
			}
			res.Checked++
			// Recompute location from arrivals.
			in, err := h.svc.buildLocateInput(tx, id, 0)
			if err != nil {
				continue
			}
			if len(in.Arrivals) == 0 {
				continue
			}
			out := seismo.Locate(in)
			// Compare with stored result.
			stored, err := h.svc.st.GetLocation(tx, id)
			if err != nil {
				continue
			}
			drift := seismo.DistanceKm(stored.Lat, stored.Lon, out.Lat, out.Lon)
			depthDrift := math.Abs(stored.DepthKm - out.DepthKm) / 111.0 // rough km equivalent
			equiv := drift + depthDrift
			rec := domain.ReconcileRecord{
				EventID:          id,
				StoredLat:        stored.Lat,
				StoredLon:        stored.Lon,
				StoredDepth:      stored.DepthKm,
				StoredOriginTime: stored.OriginTime,
				RecomputedLat:    out.Lat,
				RecomputedLon:     out.Lon,
				RecomputedDepth:   out.DepthKm,
				RecomputedOrigin: isoOf(out.OriginEpoch),
				DriftKm:          seismo.RoundTo(equiv, 3),
			}
			if equiv > h.svc.cfg.ReconcileDriftKm {
				rec.Status = "mismatch"
				res.Mismatched++
				res.AlarmsAdded++
				_ = h.svc.st.AddAlarm(tx, id, 0, domain.AlarmReconcileMismatch,
					fmt.Sprintf("reconcile drift %.3f km exceeds %.1f km", equiv, h.svc.cfg.ReconcileDriftKm),
					h.svc.clk.Now().Format("2006-01-02T15:04:05Z07:00"))
			} else {
				rec.Status = "match"
			}
			_ = h.svc.st.SaveReconcile(tx, rec)
		}
		return nil
	})
	return res, err
}

// ListReconcile returns all reconcile records.
func (s *Services) ListReconcile() ([]domain.ReconcileRecord, error) {
	return s.st.ListReconcile()
}

// ListAlarms returns alarms optionally filtered by event.
func (s *Services) ListAlarms(eventID int) ([]domain.Alarm, error) {
	out, err := s.st.ListAlarms(eventID)
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []domain.Alarm{}
	}
	return out, nil
}

// ResolveAlarm marks an alarm resolved.
func (s *Services) ResolveAlarm(ctx context.Context, id int) error {
	return s.st.InTx(func(tx *sqlTx) error {
		return s.st.ResolveAlarm(tx, id)
	})
}

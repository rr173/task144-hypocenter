package service

import (
	"context"
	"fmt"

	"task144-hypocenter/internal/domain"
)

// EventSummary is the consolidated report for an event.
type EventSummary struct {
	Event          domain.SeismicEvent     `json:"event"`
	Location       domain.LocationResult   `json:"location"`
	Magnitudes     []domain.Magnitude       `json:"magnitudes"`
	QuickReport    *domain.QuickReport      `json:"quick_report"`
	FocalMechanism *domain.FocalMechanism   `json:"focal_mechanism"`
	Alarms         []domain.Alarm           `json:"alarms"`
	Reconcile      *domain.ReconcileRecord  `json:"reconcile"`
}

// EventSummary builds the consolidated report for an event.
func (s *Services) EventSummary(ctx context.Context, eventID int) (EventSummary, error) {
	var out EventSummary
	mErr := s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		out.Event = e
		if lr, err := s.st.GetLocation(tx, eventID); err == nil {
			out.Location = lr
		}
		if mags, err := s.st.GetMagnitudes(tx, eventID); err == nil {
			out.Magnitudes = mags
		}
		if out.Magnitudes == nil {
			out.Magnitudes = []domain.Magnitude{}
		}
		if qr, err := s.st.LatestQuickReport(tx, eventID); err == nil {
			out.QuickReport = &qr
		}
		if fm, err := s.st.GetFocalMechanism(tx, eventID); err == nil {
			out.FocalMechanism = &fm
		}
		// alarms filtered by event.
		alarms, err := s.st.ListAlarms(eventID)
		if err != nil {
			return err
		}
		out.Alarms = alarms
		return nil
	})
	if mErr != nil {
		return EventSummary{}, mErr
	}
	// reconcile record (stored separately; not tx-scoped but read-only here).
	if recs, err := s.ListReconcile(); err == nil {
		for _, r := range recs {
			if r.EventID == eventID {
				out.Reconcile = &r
				break
			}
		}
	}
	if out.Location.EventID == 0 {
		return out, fmt.Errorf("%w: no location for event %d", domain.ErrNotFound, eventID)
	}
	return out, nil
}

// AdminReset wipes all business data (smoke / tests).
func (s *Services) AdminReset() error {
	return s.st.ResetAll()
}

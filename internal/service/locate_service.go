package service

import (
	"context"
	"errors"
	"fmt"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// buildLocateInput assembles the seismo.LocateInput from persisted arrivals.
// modelID 0 means "use the event's linked model".
func (s *Services) buildLocateInput(tx *sqlTx, eventID int, modelID int) (seismo.LocateInput, error) {
	in := seismo.LocateInput{}
	if modelID == 0 {
		var err error
		modelID, err = s.st.EventVelocityModelID(tx, eventID)
		if err != nil {
			return in, err
		}
	}
	vm, err := s.st.GetVelocityModel(tx, modelID)
	if err != nil {
		return in, err
	}
	layers := make([]seismo.LayerEntry, 0, len(vm.Layers))
	for _, l := range vm.Layers {
		layers = append(layers, seismo.LayerEntry{TopDepthKm: l.TopDepthKm, Vp: l.Vp, Vs: l.Vs})
	}
	in.Model = seismo.LayeredModel{Layers: layers}
	arrivals, err := s.st.ArrivalsForEvent(tx, eventID)
	if err != nil {
		return in, err
	}
	stations, err := s.st.AllStationsTx(tx)
	if err != nil {
		return in, err
	}
	for _, a := range arrivals {
		st, ok := stations[a.StationCode]
		if !ok {
			continue
		}
		ao := seismo.ArrivalObs{
			StationLat:   st.Lat,
			StationLon:   st.Lon,
			StationCode:  st.Code,
			Phase:        a.Phase,
			ArrivalEpoch: epochOf(a.ArrivalTime),
			AmplitudeMM:  a.AmplitudeMM,
			PeriodS:      a.PeriodS,
		}
		switch a.FirstMotion {
		case domain.MotionUp:
			ao.FirstMotion = domain.MotionUp
		case domain.MotionDown:
			ao.FirstMotion = domain.MotionDown
		default:
			ao.FirstMotion = domain.MotionNone
		}
		in.Arrivals = append(in.Arrivals, ao)
	}
	return in, nil
}

// toLocationResult converts the seismo output to a domain result.
func toLocationResult(eventID int, out seismo.LocateOutput) domain.LocationResult {
	lr := domain.LocationResult{
		EventID:    eventID,
		Lat:        out.Lat,
		Lon:        out.Lon,
		DepthKm:    out.DepthKm,
		OriginTime: isoOf(out.OriginEpoch),
		RMS:        out.RMS,
		Gap:        out.Gap,
		NStations:  out.NStations,
		Method:     out.Method,
		Residuals:  out.Residuals,
	}
	return lr
}

// Locate runs the locator and persists the result. It returns the location
// result plus a flag indicating whether the result qualifies as a definitive
// ("geiger") location (n_stations >= MinStations and gap <= MaxGapDeg).
func (s *Services) Locate(ctx context.Context, eventID int, modelID int) (domain.LocationResult, bool, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var lr domain.LocationResult
	var definitive bool
	err := s.st.InTx(func(tx *sqlTx) error {
		in, err := s.buildLocateInput(tx, eventID, modelID)
		if err != nil {
			return err
		}
		if len(in.Arrivals) == 0 {
			return fmt.Errorf("%w: event has no arrivals", domain.ErrInvalid)
		}
		out := seismo.Locate(in)
		lr = toLocationResult(eventID, out)
		definitive = out.NStations >= s.cfg.MinStations && out.Gap <= s.cfg.MaxGapDeg
		if !definitive {
			lr.Method = domain.LocInitial
			// Flag alarm for insufficient coverage.
			if out.NStations < s.cfg.MinStations {
				_ = s.st.AddAlarm(tx, eventID, 0, domain.AlarmInsufficientStations,
					fmt.Sprintf("only %d stations (need %d)", out.NStations, s.cfg.MinStations),
					s.clk.Now().Format("2006-01-02T15:04:05Z07:00"))
			} else if out.Gap > s.cfg.MaxGapDeg {
				_ = s.st.AddAlarm(tx, eventID, 0, domain.AlarmHighGap,
					fmt.Sprintf("azimuthal gap %.0f° exceeds %.0f°", out.Gap, s.cfg.MaxGapDeg),
					s.clk.Now().Format("2006-01-02T15:04:05Z07:00"))
			}
		}
		if err := s.st.SaveLocation(tx, lr); err != nil {
			return err
		}
		newStatus := domain.EventLocated
		if e, err := s.st.GetEvent(tx, eventID); err == nil && e.Status == domain.EventQuickReported {
			newStatus = domain.EventQuickReported
		}
		return s.st.UpdateEventLocation(tx, eventID, lr.Lat, lr.Lon, lr.DepthKm, lr.OriginTime, newStatus)
	})
	return lr, definitive, err
}

// LocateRefine re-runs the locator after dropping the worst-residual station.
// At least MinStations+1 arrivals are required beforehand.
func (s *Services) LocateRefine(ctx context.Context, eventID int, modelID int) (domain.LocationResult, bool, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var lr domain.LocationResult
	var definitive bool
	err := s.st.InTx(func(tx *sqlTx) error {
		in, err := s.buildLocateInput(tx, eventID, modelID)
		if err != nil {
			return err
		}
		if len(in.Arrivals) < s.cfg.MinStations+1 {
			return fmt.Errorf("%w: need at least %d arrivals to refine", domain.ErrInsufficientStations, s.cfg.MinStations+1)
		}
		// First pass to find the worst-residual station.
		out := seismo.Locate(in)
		worstIdx := -1
		worstAbs := -1.0
		for i, r := range out.Residuals {
			if r.Residual < 0 {
				r.Residual = -r.Residual
			}
			if r.Residual > worstAbs {
				worstAbs = r.Residual
				worstIdx = i
			}
		}
		if worstIdx >= 0 {
			// Drop that arrival for the refined pass.
			in.Arrivals = append(in.Arrivals[:worstIdx], in.Arrivals[worstIdx+1:]...)
		}
		out = seismo.Locate(in)
		lr = toLocationResult(eventID, out)
		definitive = out.NStations >= s.cfg.MinStations && out.Gap <= s.cfg.MaxGapDeg
		if !definitive {
			lr.Method = domain.LocInitial
		}
		if err := s.st.SaveLocation(tx, lr); err != nil {
			return err
		}
		return s.st.UpdateEventLocation(tx, eventID, lr.Lat, lr.Lon, lr.DepthKm, lr.OriginTime, domain.EventLocated)
	})
	return lr, definitive, err
}

// GetLocation returns the stored location result.
func (s *Services) GetLocation(ctx context.Context, eventID int) (domain.LocationResult, error) {
	var lr domain.LocationResult
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetLocation(tx, eventID)
		lr = v
		return err
	}); err != nil {
		return domain.LocationResult{}, err
	}
	if lr.EventID == 0 {
		return domain.LocationResult{}, domain.ErrNotFound
	}
	return lr, nil
}

// ensure Located status (guard used by magnitude/report).
var errNotLocated = errors.New("event not located")

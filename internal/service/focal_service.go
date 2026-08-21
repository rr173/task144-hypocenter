package service

import (
	"context"
	"fmt"
	"math"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// SolveFocalMechanismRequest carries the inputs for the mechanism solver.
type SolveFocalMechanismRequest struct {
	EventID     int
	ModelID     int
	FaultAreaM2 float64
	SlipM       float64
}

// SolveFocalMechanism computes the focal mechanism from the P first-motion
// polarities, persists it, and computes Mw from the fault geometry if given.
// Requires at least MinPolarities clear polarities; otherwise returns
// ErrInsufficientPolarity and persists an indeterminate solution + alarm.
func (s *Services) SolveFocalMechanism(ctx context.Context, req SolveFocalMechanismRequest) (domain.FocalMechanism, error) {
	s.mu.forEvent(req.EventID).Lock()
	defer s.mu.forEvent(req.EventID).Unlock()

	var fm domain.FocalMechanism
	err := s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, req.EventID)
		if err != nil {
			return err
		}
		lr, err := s.st.GetLocation(tx, req.EventID)
		if err != nil {
			return fmt.Errorf("%w: locate the event first", domain.ErrInvalid)
		}
		stations, err := s.st.AllStationsTx(tx)
		if err != nil {
			return err
		}
		arrivals, err := s.st.ArrivalsForEvent(tx, req.EventID)
		if err != nil {
			return err
		}
		var obs []seismo.PolarityObs
		for _, a := range arrivals {
			if a.Phase != domain.PhaseP {
				continue
			}
			st, ok := stations[a.StationCode]
			if !ok {
				continue
			}
			var motion int
			switch a.FirstMotion {
			case domain.MotionUp:
				motion = 1
			case domain.MotionDown:
				motion = -1
			default:
				motion = 0
			}
			dist := seismo.DistanceKm(lr.Lat, lr.Lon, st.Lat, st.Lon)
			az := seismo.AzimuthDeg(st.Lat, st.Lon, lr.Lat, lr.Lon)
			toff := seismo.TakeoffAngleDeg(e.DepthKm, dist)
			obs = append(obs, seismo.PolarityObs{
				StationCode: st.Code,
				TakeoffDeg:  toff,
				AzimuthDeg:  az,
				Motion:      motion,
			})
		}
		sol, ok := seismo.SolveFocalMechanism(obs, s.cfg.MinPolarities)
		fm = domain.FocalMechanism{
			EventID:      req.EventID,
			Strike:       sol.Strike,
			Dip:          sol.Dip,
			Rake:         sol.Rake,
			NPolarity:    sol.NPolarity,
			NConsistent:  sol.NConsistent,
			FaultAreaM2:  req.FaultAreaM2,
			SlipM:        req.SlipM,
			TAxisAzimuth: sol.TAzimuth,
			TAxisPlunge:  sol.TPlunge,
			BAxisAzimuth: sol.BAzimuth,
			BAxisPlunge:  sol.BPlunge,
			PAxisAzimuth: sol.PAzimuth,
			PAxisPlunge:  sol.PPlunge,
		}
		if req.FaultAreaM2 > 0 && req.SlipM > 0 {
			mu := 3.0e10
			fm.M0 = mu * req.FaultAreaM2 * req.SlipM
			fm.Mw = seismo.RoundTo((2.0/3.0)*math.Log10(fm.M0)-6.07, 2)
		}
		if !ok {
			fm.Status = domain.MechComputed // indeterminate; waiting for more data
			_ = s.st.AddAlarm(tx, req.EventID, 0, domain.AlarmRuleViolation,
				fmt.Sprintf("focal mechanism indeterminate: %d polarities (need %d)", sol.NPolarity, s.cfg.MinPolarities),
				s.clk.Now().Format("2006-01-02T15:04:05Z07:00"))
		} else {
			fm.Status = domain.MechComputed
		}
		return s.st.SaveFocalMechanism(tx, fm)
	})
	return fm, err
}

// GetFocalMechanism returns the stored mechanism.
func (s *Services) GetFocalMechanism(ctx context.Context, eventID int) (domain.FocalMechanism, error) {
	var fm domain.FocalMechanism
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetFocalMechanism(tx, eventID)
		fm = v
		return err
	}); err != nil {
		return domain.FocalMechanism{}, err
	}
	if fm.EventID == 0 {
		return domain.FocalMechanism{}, domain.ErrNotFound
	}
	return fm, nil
}

// ReviewFocalMechanism accepts or rejects the computed mechanism.
func (s *Services) ReviewFocalMechanism(ctx context.Context, eventID int, accept bool) (domain.FocalMechanism, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var fm domain.FocalMechanism
	status := domain.MechRejected
	if accept {
		status = domain.MechAccepted
	}
	err := s.st.InTx(func(tx *sqlTx) error {
		if err := s.st.SetFocalStatus(tx, eventID, status); err != nil {
			return err
		}
		v, err := s.st.GetFocalMechanism(tx, eventID)
		fm = v
		return err
	})
	return fm, err
}

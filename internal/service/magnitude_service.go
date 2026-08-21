package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/idlib"
	"task144-hypocenter/internal/seismo"
)

// ComputeMagnitudeRequest carries the per-station magnitude measurements for
// an event, plus the optional fault geometry for the moment magnitude.
type ComputeMagnitudeRequest struct {
	EventID      int
	ModelID      int // 0 = use event's linked model
	FaultAreaM2  float64
	SlipM        float64
	BodyAmpUm    float64 // single representative P amplitude μm (applied to all stations if >0)
	SurfAmpUm    float64 // single representative surface-wave amplitude μm
}

// MagnitudeOutput is the computed result.
type MagnitudeOutput struct {
	Magnitudes   []domain.Magnitude `json:"magnitudes"`
	PrimaryType  domain.MagType     `json:"primary_type"`
	PrimaryValue float64            `json:"primary_value"`
}

// ComputeMagnitudes computes all magnitude scales that have data, selects the
// primary, persists them, and advances the event to magnitude_set. Stations
// that contributed P arrivals with amplitude/period are used; if BodyAmpUm /
// SurfAmpUm are provided they apply as the representative amplitude.
func (s *Services) ComputeMagnitudes(ctx context.Context, req ComputeMagnitudeRequest) (MagnitudeOutput, error) {
	s.mu.forEvent(req.EventID).Lock()
	defer s.mu.forEvent(req.EventID).Unlock()

	var out MagnitudeOutput
	err := s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, req.EventID)
		if err != nil {
			return err
		}
		// Magnitudes need a located event (epicentre) to compute distances.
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
		// Build per-station measurement rows keyed on station code.
		min := seismo.MagnitudeInput{DepthKm: e.DepthKm}
		seen := map[string]bool{}
		for _, a := range arrivals {
			st, ok := stations[a.StationCode]
			if !ok {
				continue
			}
			if seen[a.StationCode] {
				continue
			}
			seen[a.StationCode] = true
			dist := seismo.DistanceKm(lr.Lat, lr.Lon, st.Lat, st.Lon)
			ms := seismo.MagStation{
				Code:       st.Code,
				DistanceKm: dist,
				AmplitudeMM: a.AmplitudeMM,
				PeriodS:    a.PeriodS,
				BodyAmpUm:  req.BodyAmpUm,
				SurfAmpUm:  req.SurfAmpUm,
			}
			min.Stations = append(min.Stations, ms)
		}
		results, primary, ok := seismo.ComputeMagnitudes(min, req.FaultAreaM2, req.SlipM)
		if !ok {
			return fmt.Errorf("%w: no magnitude could be computed", domain.ErrInvalid)
		}
		for typ, r := range results {
			out.Magnitudes = append(out.Magnitudes, domain.Magnitude{
				EventID:   req.EventID,
				Type:      domain.MagType(typ),
				Value:     r.Value,
				NStations: r.NStations,
				Stddev:    r.Stddev,
				IsPrimary: typ == primary,
			})
		}
		if err := s.st.SaveMagnitudes(tx, req.EventID, out.Magnitudes, domain.MagType(primary)); err != nil {
			return err
		}
		out.PrimaryType = domain.MagType(primary)
		out.PrimaryValue = results[primary].Value
		return s.st.SetEventMagnitude(tx, req.EventID, out.PrimaryValue, domain.MagType(primary), domain.EventMagnitudeSet)
	})
	return out, err
}

// GetMagnitudes returns the stored magnitude estimates.
func (s *Services) GetMagnitudes(ctx context.Context, eventID int) ([]domain.Magnitude, error) {
	var out []domain.Magnitude
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetMagnitudes(tx, eventID)
		out = v
		return err
	}); err != nil {
		return nil, err
	}
	if out == nil {
		out = []domain.Magnitude{}
	}
	return out, nil
}

// quickReportBody builds the bulletin text for an event, tagged with a
// correlation id from idlib so each issued bulletin is uniquely referenceable
// across the auto-release / revise / correction lifecycle.
func (s *Services) quickReportBody(e domain.SeismicEvent, lr domain.LocationResult) string {
	magStr := ""
	if e.PrimaryType != "" {
		magStr = fmt.Sprintf("M=%.1f(%s) ", e.PrimaryMag, e.PrimaryType)
	}
	cid := idlib.NextID()
	return fmt.Sprintf("速报[%s]：%s发震时刻 %s 震中(%.4f,%.4f) 深度%.1fkm 残差RMS=%.2fs 定位方法=%s",
		cid, magStr, e.OriginTime, lr.Lat, lr.Lon, lr.DepthKm, lr.RMS, lr.Method)
}

// GenerateQuickReport creates (and possibly auto-releases) a quick report.
// If the primary magnitude is >= AutoReportMagML and the location is definitive,
// the report is auto-released (status auto_released, kind auto_C). Otherwise it
// stays in draft and an alarm records the threshold miss.
func (s *Services) GenerateQuickReport(ctx context.Context, eventID int) (domain.QuickReport, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var qr domain.QuickReport
	err := s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		lr, err := s.st.GetLocation(tx, eventID)
		if err != nil {
			return fmt.Errorf("%w: locate the event first", domain.ErrInvalid)
		}
		// Need at least one magnitude.
		mags, err := s.st.GetMagnitudes(tx, eventID)
		if err != nil {
			return err
		}
		if len(mags) == 0 {
			return fmt.Errorf("%w: compute magnitudes first", domain.ErrInvalid)
		}
		// Update the event's stored magnitude (in case it drifted).
		for _, m := range mags {
			if m.IsPrimary {
				e.PrimaryMag = m.Value
				e.PrimaryType = m.Type
			}
		}
		qr = domain.QuickReport{
			EventID:     eventID,
			PriorRevision: e.Revision,
			ReleasedAt:  s.clk.Now().Format(time.RFC3339),
			Body:        s.quickReportBody(e, lr),
		}
		definitive := lr.Method == domain.LocGeiger || (lr.NStations >= s.cfg.MinStations && lr.Gap <= s.cfg.MaxGapDeg)
		if e.PrimaryMag >= s.cfg.AutoReportMagML && definitive {
			qr.Status = domain.ReportAutoReleased
			qr.ReleaseKind = domain.ReleaseAuto
			if err := s.st.SetEventStatus(tx, eventID, domain.EventQuickReported); err != nil {
				return err
			}
		} else {
			qr.Status = domain.ReportDraft
			qr.ReleaseKind = domain.ReleaseFormal
			_ = s.st.AddAlarm(tx, eventID, 0, domain.AlarmRuleViolation,
				fmt.Sprintf("auto-release withheld: mag %.1f < %.1f or non-definitive location", e.PrimaryMag, s.cfg.AutoReportMagML),
				s.clk.Now().Format(time.RFC3339))
		}
		return s.st.SaveQuickReport(tx, qr)
	})
	return qr, err
}

// GetQuickReport returns the latest quick report.
func (s *Services) GetQuickReport(ctx context.Context, eventID int) (domain.QuickReport, error) {
	var qr domain.QuickReport
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.LatestQuickReport(tx, eventID)
		qr = v
		return err
	}); err != nil {
		return domain.QuickReport{}, err
	}
	return qr, nil
}

// ReviseQuickReport re-locates / re-computes and issues a correction if the
// new magnitude differs by >= ReviseMagDiff or the epicentre moved by
// >= RevisePosDriftKm. newOriginTime/newLat/newLon/newDepth let the caller
// supply revised hypocentre parameters (from human review); zero values keep
// the current ones.
func (s *Services) ReviseQuickReport(ctx context.Context, eventID int, newOriginTime string, newLat, newLon, newDepth float64, newMag float64) (domain.QuickReport, error) {
	s.mu.forEvent(eventID).Lock()
	defer s.mu.forEvent(eventID).Unlock()

	var qr domain.QuickReport
	err := s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		prior, err := s.st.LatestQuickReport(tx, eventID)
		if err != nil {
			return err
		}
		// Apply revisions.
		oldLat, oldLon := e.Lat, e.Lon
		updated := e
		if newOriginTime != "" {
			if _, err := time.Parse(time.RFC3339, newOriginTime); err != nil {
				return fmt.Errorf("%w: origin_time must be RFC3339", domain.ErrInvalid)
			}
			updated.OriginTime = newOriginTime
		}
		if newLat != 0 {
			updated.Lat = newLat
		}
		if newLon != 0 {
			updated.Lon = newLon
		}
		if newDepth > 0 {
			updated.DepthKm = newDepth
		}
		drift := seismo.DistanceKm(oldLat, oldLon, updated.Lat, updated.Lon)
		magDiff := math.Abs(newMag - updated.PrimaryMag)
		if newMag > 0 {
			updated.PrimaryMag = newMag
		}
		// Issue a correction only when a meaningful change occurred.
		needsCorrection := magDiff >= s.cfg.ReviseMagDiff || drift >= s.cfg.RevisePosDriftKm
		if err := s.st.UpdateEventLocation(tx, eventID, updated.Lat, updated.Lon, updated.DepthKm, updated.OriginTime, domain.EventReviewed); err != nil {
			return err
		}
		if err := s.st.SetEventMagnitude(tx, eventID, updated.PrimaryMag, updated.PrimaryType, domain.EventReviewed); err != nil {
			return err
		}
		if err := s.st.BumpRevision(tx, eventID); err != nil {
			return err
		}
		// Reload for the body (to pick up the bumped revision and new mag).
		updated, _ = s.st.GetEvent(tx, eventID)
		lr, _ := s.st.GetLocation(tx, eventID)
		// Sync the location_result row to the revised hypocentre (so it matches
		// the event row; the locator is not re-run on a human revision).
		if lr.EventID != 0 {
			lr.Lat = updated.Lat
			lr.Lon = updated.Lon
			lr.DepthKm = updated.DepthKm
			lr.OriginTime = updated.OriginTime
			_ = s.st.SaveLocation(tx, lr)
		}
		qr = domain.QuickReport{
			EventID:     eventID,
			PriorRevision: prior.PriorRevision + 1,
			ReleasedAt:  s.clk.Now().Format(time.RFC3339),
			Body:        s.quickReportBody(updated, lr),
			Status:      domain.ReportCorrected,
		}
		if needsCorrection {
			qr.ReleaseKind = domain.ReleaseCorrect
		} else {
			// No material change: still record a reviewed report, formal kind.
			qr.ReleaseKind = domain.ReleaseFormal
			qr.Status = domain.ReportReviewed
		}
		return s.st.SaveQuickReport(tx, qr)
	})
	return qr, err
}

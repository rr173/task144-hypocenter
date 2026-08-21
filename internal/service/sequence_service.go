package service

import (
	"context"
	"fmt"
	"time"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
)

// CreateSequenceRequest defines an aftershock sequence window.
type CreateSequenceRequest struct {
	MainshockID int
	WindowDays  int
	RadiusKm    float64
	MagOffset    float64 // default 0.5
}

// CreateAftershockSequence identifies aftershocks within the window, computes
// the b-value, classifies the sequence, and persists it.
func (s *Services) CreateAftershockSequence(ctx context.Context, req CreateSequenceRequest) (domain.AftershockSequence, error) {
	if req.WindowDays <= 0 || req.RadiusKm <= 0 {
		return domain.AftershockSequence{}, fmt.Errorf("%w: window_days and radius_km must be positive", domain.ErrInvalid)
	}
	// MagOffset is the lower completeness threshold: 0 means no floor (include
	// every event in the window that is below the mainshock magnitude). A
	// negative value is normalised to 0.
	if req.MagOffset < 0 {
		req.MagOffset = 0
	}
	mu := s.mu.forEvent(req.MainshockID)
	mu.Lock()
	defer mu.Unlock()

	var seq domain.AftershockSequence
	err := s.st.InTx(func(tx *sqlTx) error {
		mainshock, err := s.st.GetEvent(tx, req.MainshockID)
		if err != nil {
			return err
		}
		// Candidate aftershocks = all events in the catalog (except the mainshock).
		all, err := s.st.ListEventIDs(tx)
		if err != nil {
			return err
		}
		var candidates []seismo.AftershockCandidate
		for _, eid := range all {
			if eid == req.MainshockID {
				continue
			}
			c, err := s.st.GetEvent(tx, eid)
			if err != nil {
				continue
			}
			ot, err := time.Parse(time.RFC3339, c.OriginTime)
			if err != nil {
				continue
			}
			candidates = append(candidates, seismo.AftershockCandidate{
				ID: c.ID, Lat: c.Lat, Lon: c.Lon, Mag: c.PrimaryMag, Epoch: float64(ot.Unix()),
			})
		}
		mainOT, err := time.Parse(time.RFC3339, mainshock.OriginTime)
		if err != nil {
			return err
		}
		in := seismo.AftershockInput{
			MainshockLat: mainshock.Lat,
			MainshockLon: mainshock.Lon,
			MainshockMag: mainshock.PrimaryMag,
			MainshockEpoch: float64(mainOT.Unix()),
			WindowDays: req.WindowDays,
			RadiusKm:   req.RadiusKm,
			MagOffset:  req.MagOffset,
			Candidates: candidates,
		}
		res := seismo.IdentifyAftershocks(in, s.cfg.MinForBValue)
		seq = domain.AftershockSequence{
			MainshockID: req.MainshockID,
			WindowDays:  req.WindowDays,
			RadiusKm:    req.RadiusKm,
			MagFloor:    req.MagOffset,
			BValue:      res.BValue.B,
			AValue:       res.BValue.A,
			SeqType:      domain.SequenceType(res.SeqType),
			Status:       domain.SeqAnalyzed,
			AftershockIDs: res.AftershockIDs,
		}
		if len(res.AftershockIDs) == 0 {
			seq.Status = domain.SeqOpen
		}
		id, err := s.st.CreateSequence(tx, seq)
		if err != nil {
			return err
		}
		seq.ID = id
		return nil
	})
	return seq, err
}

// GetSequence returns a sequence.
func (s *Services) GetSequence(ctx context.Context, id int) (domain.AftershockSequence, error) {
	var seq domain.AftershockSequence
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetSequence(tx, id)
		seq = v
		return err
	}); err != nil {
		return domain.AftershockSequence{}, err
	}
	if seq.ID == 0 {
		return domain.AftershockSequence{}, domain.ErrNotFound
	}
	return seq, nil
}

// RecomputeBValue re-runs the b-value fit (maximum likelihood) on the
// sequence's aftershocks and persists it.
func (s *Services) RecomputeBValue(ctx context.Context, seqID int) (domain.AftershockSequence, error) {
	var seq domain.AftershockSequence
	err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetSequence(tx, seqID)
		if err != nil {
			return err
		}
		seq = v
		if seq.Status == domain.SeqClosed {
			return domain.ErrSequenceClosed
		}
		var mags []float64
		for _, eid := range seq.AftershockIDs {
			e, err := s.st.GetEvent(tx, eid)
			if err != nil {
				continue
			}
			mags = append(mags, e.PrimaryMag)
		}
		if br, ok := seismo.BValueMaximumLikelihood(mags, s.cfg.MinForBValue); ok {
			seq.BValue = br.B
			seq.AValue = br.A
			return s.st.UpdateSequence(tx, seqID, br.B, br.A, seq.SeqType, seq.Status)
		}
		return nil
	})
	return seq, err
}

// Package service orchestrates the seismo computations against the store,
// owns the event state machine, the quick-report workflow, the focal-mechanism
// and aftershock sequences, and the restart-reconciliation. Every mutating
// operation runs inside a store transaction; per-event work is serialised by
// a mutex keyed on the event id so concurrent callers cannot produce torn
// derived results.
package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/seismo"
	"task144-hypocenter/internal/store"
)

// Config holds tunable thresholds; defaults are the locked interpretations.
type Config struct {
	MinStations      int     // minimum station count for a definitive location (4)
	MaxGapDeg        float64 // maximum azimuthal gap for a definitive location (270)
	AutoReportMagML  float64 // minimum ML to auto-release a quick report (2.0)
	ReviseMagDiff    float64 // magnitude delta to issue a correction (0.3)
	RevisePosDriftKm float64 // epicentre drift to issue a correction (5)
	MinPolarities    int     // minimum clear P first-motion polarities (8)
	MinForBValue     int     // minimum aftershocks to compute b-value (5)
	ReconcileDriftKm float64 // drift threshold for reconcile alarm (0.5 horizontal equiv)
}

// DefaultConfig returns the locked-default thresholds.
func DefaultConfig() Config {
	return Config{
		MinStations:      4,
		MaxGapDeg:        270,
		AutoReportMagML:  2.0,
		ReviseMagDiff:    0.3,
		RevisePosDriftKm: 5,
		MinPolarities:    8,
		MinForBValue:     5,
		ReconcileDriftKm: 0.5,
	}
}

// Services is the bundle the HTTP layer depends on.
type Services struct {
	cfg Config
	st  *store.Store
	clk clock.Clock
	mu  muMap
}

type muMap struct {
	global sync.Mutex // guards the map itself
	per    map[int]*sync.Mutex
}

func (m *muMap) forEvent(id int) *sync.Mutex {
	m.global.Lock()
	defer m.global.Unlock()
	if m.per == nil {
		m.per = map[int]*sync.Mutex{}
	}
	mu, ok := m.per[id]
	if !ok {
		mu = &sync.Mutex{}
		m.per[id] = mu
	}
	return mu
}

// New opens a service over a store with the default config and real clock.
func New(st *store.Store) *Services {
	return &Services{cfg: DefaultConfig(), st: st, clk: clock.Real{}}
}

// NewWithClock opens a service with an injected clock (tests).
func NewWithClock(st *store.Store, clk clock.Clock) *Services {
	return &Services{cfg: DefaultConfig(), st: st, clk: clk}
}

// Config returns the effective config.
func (s *Services) Config() Config { return s.cfg }

// SetConfig overrides config (used by tests).
func (s *Services) SetConfig(cfg Config) { s.cfg = cfg }

// --- networks & stations ---

// CreateNetwork registers a monitoring network.
func (s *Services) CreateNetwork(ctx context.Context, code, name string) (domain.Network, error) {
	if code == "" {
		return domain.Network{}, fmt.Errorf("%w: network code required", domain.ErrInvalid)
	}
	var net domain.Network
	if err := s.st.InTx(func(tx *sqlTx) error {
		id, err := s.st.CreateNetwork(tx, code, name)
		if err != nil {
			return err
		}
		net = domain.Network{ID: id, Code: code, Name: name}
		return nil
	}); err != nil {
		return domain.Network{}, err
	}
	return net, nil
}

// ListNetworks returns all networks.
func (s *Services) ListNetworks() ([]domain.Network, error) { return s.st.ListNetworks() }

// CreateStation registers a station under a network.
func (s *Services) CreateStation(ctx context.Context, st domain.Station) error {
	if st.Code == "" {
		return fmt.Errorf("%w: station code required", domain.ErrInvalid)
	}
	if st.Lat < -90 || st.Lat > 90 || st.Lon < -180 || st.Lon > 180 {
		return fmt.Errorf("%w: lat/lon out of range", domain.ErrInvalid)
	}
	return s.st.InTx(func(tx *sqlTx) error {
		return s.st.CreateStation(tx, st)
	})
}

// ListStations returns stations optionally filtered by network.
func (s *Services) ListStations(networkID int) ([]domain.Station, error) {
	return s.st.ListStations(networkID)
}

// UpdateStation toggles online + sensitivity.
func (s *Services) UpdateStation(ctx context.Context, code string, online bool, sensitivity float64) error {
	return s.st.InTx(func(tx *sqlTx) error {
		return s.st.UpdateStation(tx, code, online, sensitivity)
	})
}

// CreateVelocityModel registers a layered velocity model.
func (s *Services) CreateVelocityModel(ctx context.Context, name string, layers []domain.VelocityLayer) (int, error) {
	if name == "" {
		return 0, fmt.Errorf("%w: velocity model name required", domain.ErrInvalid)
	}
	if err := seismo.ValidateVelocityLayers(layers); err != nil {
		return 0, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	var id int
	if err := s.st.InTx(func(tx *sqlTx) error {
		vid, err := s.st.CreateVelocityModel(tx, name, layers)
		if err != nil {
			return err
		}
		id = vid
		return nil
	}); err != nil {
		return 0, err
	}
	return id, nil
}

// GetVelocityModel fetches a model.
func (s *Services) GetVelocityModel(ctx context.Context, id int) (domain.VelocityModel, error) {
	var m domain.VelocityModel
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetVelocityModel(tx, id)
		m = v
		return err
	}); err != nil {
		return domain.VelocityModel{}, err
	}
	return m, nil
}

// --- events ---

// CreateEvent registers a new seismic event. The provided lat/lon/depth/
// origin_time are a preliminary guess; the real values come from Locate.
func (s *Services) CreateEvent(ctx context.Context, originTime string, lat, lon, depth float64) (domain.SeismicEvent, error) {
	if _, err := time.Parse(time.RFC3339, originTime); err != nil {
		return domain.SeismicEvent{}, fmt.Errorf("%w: origin_time must be RFC3339: %v", domain.ErrInvalid, err)
	}
	if depth < 0 {
		return domain.SeismicEvent{}, fmt.Errorf("%w: depth must be >= 0", domain.ErrInvalid)
	}
	var e domain.SeismicEvent
	if err := s.st.InTx(func(tx *sqlTx) error {
		e = domain.SeismicEvent{
			OriginTime: originTime,
			Lat:        lat,
			Lon:        lon,
			DepthKm:    depth,
			Status:     domain.EventDetected,
			CreatedAt:  s.clk.Now().Format(time.RFC3339),
		}
		id, err := s.st.CreateEvent(tx, e)
		if err != nil {
			return err
		}
		e.ID = id
		return nil
	}); err != nil {
		return domain.SeismicEvent{}, err
	}
	return e, nil
}

// GetEvent fetches an event.
func (s *Services) GetEvent(ctx context.Context, id int) (domain.SeismicEvent, error) {
	var e domain.SeismicEvent
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.GetEvent(tx, id)
		e = v
		return err
	}); err != nil {
		return domain.SeismicEvent{}, err
	}
	return e, nil
}

// ListEvents returns events filtered by time range and minimum magnitude.
func (s *Services) ListEvents(fromISO, toISO string, minMag float64, limit int) ([]domain.SeismicEvent, error) {
	return s.st.ListEvents(fromISO, toISO, minMag, limit)
}

// AddArrivals batch-inserts phase arrivals for an event and validates causality
// (origin time <= each arrival time) and station existence.
func (s *Services) AddArrivals(ctx context.Context, eventID int, arrivals []domain.PhaseArrival) error {
	if len(arrivals) == 0 {
		return fmt.Errorf("%w: no arrivals", domain.ErrInvalid)
	}
	return s.st.InTx(func(tx *sqlTx) error {
		e, err := s.st.GetEvent(tx, eventID)
		if err != nil {
			return err
		}
		originT, err := time.Parse(time.RFC3339, e.OriginTime)
		if err != nil {
			return err
		}
		stations, err := s.st.AllStationsTx(tx)
		if err != nil {
			return err
		}
		for i := range arrivals {
			arrivals[i].EventID = eventID
			at, err := time.Parse(time.RFC3339, arrivals[i].ArrivalTime)
			if err != nil {
				return fmt.Errorf("%w: arrival_time must be RFC3339: %v", domain.ErrInvalid, err)
			}
			if at.Before(originT) {
				return domain.ErrCausalityViolation
			}
			if _, ok := stations[arrivals[i].StationCode]; !ok {
				return fmt.Errorf("%w: unknown station code %s", domain.ErrInvalid, arrivals[i].StationCode)
			}
		}
		return s.st.AddArrivals(tx, eventID, arrivals)
	})
}

// ArrivalsForEvent returns the picked arrivals.
func (s *Services) ArrivalsForEvent(ctx context.Context, eventID int) ([]domain.PhaseArrival, error) {
	var out []domain.PhaseArrival
	if err := s.st.InTx(func(tx *sqlTx) error {
		v, err := s.st.ArrivalsForEvent(tx, eventID)
		out = v
		return err
	}); err != nil {
		return nil, err
	}
	return out, nil
}

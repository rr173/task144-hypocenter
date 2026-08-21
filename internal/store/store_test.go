package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"task144-hypocenter/internal/domain"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestCreateAndGetNetwork(t *testing.T) {
	st := newTestStore(t)
	var got domain.Network
	if err := st.InTx(func(tx *sql.Tx) error {
		id, err := st.CreateNetwork(tx, "SN", "区域台网")
		if err != nil {
			return err
		}
		n, err := st.GetNetworkByCode(tx, "SN")
		if err != nil {
			return err
		}
		if n.ID != id || n.Code != "SN" {
			t.Fatalf("network mismatch: %+v", n)
		}
		got = n
		return nil
	}); err != nil {
		t.Fatalf("tx: %v", err)
	}
	if got.Code != "SN" {
		t.Fatalf("got code %s", got.Code)
	}
}

func TestCreateAndGetStation(t *testing.T) {
	st := newTestStore(t)
	if err := st.InTx(func(tx *sql.Tx) error {
		_, err := st.CreateNetwork(tx, "SN", "区域台网")
		if err != nil {
			return err
		}
		return st.CreateStation(tx, domain.Station{
			NetworkID: 1, Code: "S01", Lat: 30.0, Lon: 103.0, ElevationM: 500,
			Type: domain.StationBroadband, Sensitivity: 1, Online: true,
		})
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	stations, err := st.ListStations(0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(stations) != 1 || stations[0].Code != "S01" {
		t.Fatalf("stations: %+v", stations)
	}
}

func TestVelocityModelLayers(t *testing.T) {
	st := newTestStore(t)
	var id int
	if err := st.InTx(func(tx *sql.Tx) error {
		vid, err := st.CreateVelocityModel(tx, "crust1d", []domain.VelocityLayer{
			{TopDepthKm: 0, Vp: 6.0, Vs: 3.5},
			{TopDepthKm: 20, Vp: 6.5, Vs: 3.7},
		})
		if err != nil {
			return err
		}
		id = vid
		return nil
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := st.InTx(func(tx *sql.Tx) error {
		m, err := st.GetVelocityModel(tx, id)
		if err != nil {
			return err
		}
		if len(m.Layers) != 2 {
			t.Fatalf("layers: %d", len(m.Layers))
		}
		if m.Layers[0].Vp != 6.0 {
			t.Fatalf("layer0 vp: %v", m.Layers[0].Vp)
		}
		return nil
	}); err != nil {
		t.Fatalf("get: %v", err)
	}
}

func TestEventArrivalsRoundTrip(t *testing.T) {
	st := newTestStore(t)
	var eventID int
	if err := st.InTx(func(tx *sql.Tx) error {
		id, err := st.CreateEvent(tx, domain.SeismicEvent{
			OriginTime: "2026-01-15T09:00:00Z", Lat: 30, Lon: 103, DepthKm: 10,
			Status: domain.EventDetected, CreatedAt: "2026-01-15T09:00:00Z",
		})
		if err != nil {
			return err
		}
		eventID = id
		return st.AddArrivals(tx, id, []domain.PhaseArrival{
			{EventID: id, StationCode: "S01", Phase: domain.PhaseP, ArrivalTime: "2026-01-15T09:00:05Z", FirstMotion: domain.MotionUp, AmplitudeMM: 0.5, PeriodS: 0.5},
			{EventID: id, StationCode: "S01", Phase: domain.PhaseS, ArrivalTime: "2026-01-15T09:00:09Z", FirstMotion: domain.MotionNone, AmplitudeMM: 0.8, PeriodS: 0.8},
		})
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := st.InTx(func(tx *sql.Tx) error {
		as, err := st.ArrivalsForEvent(tx, eventID)
		if err != nil {
			return err
		}
		if len(as) != 2 {
			t.Fatalf("arrivals: %d", len(as))
		}
		if as[0].FirstMotion != domain.MotionUp {
			t.Fatalf("first motion: %s", as[0].FirstMotion)
		}
		return nil
	}); err != nil {
		t.Fatalf("get: %v", err)
	}
}

func TestResetAllClearsData(t *testing.T) {
	st := newTestStore(t)
	if err := st.InTx(func(tx *sql.Tx) error {
		_, err := st.CreateNetwork(tx, "SN", "n")
		return err
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := st.ResetAll(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	nets, err := st.ListNetworks()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(nets) != 0 {
		t.Fatalf("expected empty after reset, got %d", len(nets))
	}
}

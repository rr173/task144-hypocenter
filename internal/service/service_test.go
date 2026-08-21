package service

import (
	"database/sql"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"task144-hypocenter/internal/clock"
	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/store"
)

func newTestService(t *testing.T) (*Services, func()) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "svc.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	svc := NewWithClock(st, clock.NewFake(parseRFC3339("2026-01-15T09:00:00Z")))
	return svc, func() { _ = st.Close() }
}

func parseRFC3339(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCreateEventValidatesOriginTime(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()
	if _, err := svc.CreateEvent(context.Background(), "not-a-time", 30, 103, 10); err == nil {
		t.Fatalf("expected error for bad origin_time")
	}
	if _, err := svc.CreateEvent(context.Background(), "2026-01-15T09:00:00Z", 30, 103, -1); err == nil {
		t.Fatalf("expected error for negative depth")
	}
}

func TestAddArrivalsCausalityEnforced(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()
	if err := svc.st.InTx(func(tx *sql.Tx) error {
		_, err := svc.st.CreateNetwork(tx, "SN", "n")
		if err != nil {
			return err
		}
		return svc.st.CreateStation(tx, domain.Station{
			NetworkID: 1, Code: "S01", Lat: 30, Lon: 103, ElevationM: 0,
			Type: domain.StationBroadband, Sensitivity: 1, Online: true,
		})
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	ev, err := svc.CreateEvent(context.Background(), "2026-01-15T09:00:00Z", 30, 103, 10)
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	err = svc.AddArrivals(context.Background(), ev.ID, []domain.PhaseArrival{
		{StationCode: "S01", Phase: domain.PhaseP, ArrivalTime: "2026-01-15T08:59:00Z", FirstMotion: domain.MotionUp},
	})
	if !errors.Is(err, domain.ErrCausalityViolation) {
		t.Fatalf("expected causality violation, got %v", err)
	}
}

func TestAddArrivalsUnknownStationRejected(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()
	ev, err := svc.CreateEvent(context.Background(), "2026-01-15T09:00:00Z", 30, 103, 10)
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	err = svc.AddArrivals(context.Background(), ev.ID, []domain.PhaseArrival{
		{StationCode: "NOPE", Phase: domain.PhaseP, ArrivalTime: "2026-01-15T09:00:05Z", FirstMotion: domain.MotionUp},
	})
	if err == nil {
		t.Fatalf("expected error for unknown station")
	}
}

func TestReconcileEmptyIsNoop(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()
	res, err := svc.Reconcile().ReconcileAll(context.Background())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Checked != 0 {
		t.Fatalf("expected 0 checked, got %d", res.Checked)
	}
}

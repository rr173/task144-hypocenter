// Package store is the SQLite persistence layer for the hypocenter engine.
// One connection (SetMaxOpenConns(1)) means every read or write inside a
// transaction MUST use the tx-scoped variant (TxGet*/TxInsert*) — using the
// plain Store methods from inside a tx deadlocks, because the single
// connection is already holding the write lock.
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"

	"task144-hypocenter/internal/domain"
)

// Store wraps the database handle.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path and applies the schema.
func Open(path string) (*Store, error) {
	dsn := path
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set WAL: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set FK: %w", err)
	}
	// Single connection: avoids concurrent-writer races and lets us reason
	// about transaction isolation simply.
	db.SetMaxOpenConns(1)
	st := &Store{db: db}
	if err := st.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return st, nil
}

// Close closes the underlying database.
func (s *Store) Close() error { return s.db.Close() }

// DB exposes the handle (used by service for ad-hoc tx helpers).
func (s *Store) DB() *sql.DB { return s.db }

// InTx runs fn inside a transaction. Reads and writes inside fn must use the
// tx-scoped variants to avoid single-connection self-deadlock.
func (s *Store) InTx(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// migrate applies the schema (idempotent).
func (s *Store) migrate() error {
	_, err := s.db.Exec(schemaSQL)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS networks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS stations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  network_id INTEGER NOT NULL REFERENCES networks(id),
  code TEXT NOT NULL UNIQUE,
  lat REAL NOT NULL,
  lon REAL NOT NULL,
  elevation_m REAL NOT NULL DEFAULT 0,
  type TEXT NOT NULL,
  sensitivity REAL NOT NULL DEFAULT 1,
  online INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS velocity_models (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS velocity_layers (
  model_id INTEGER NOT NULL REFERENCES velocity_models(id),
  ord INTEGER NOT NULL,
  top_depth_km REAL NOT NULL,
  vp REAL NOT NULL,
  vs REAL NOT NULL,
  PRIMARY KEY (model_id, ord)
);
CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  origin_time TEXT NOT NULL,
  lat REAL NOT NULL,
  lon REAL NOT NULL,
  depth_km REAL NOT NULL,
  status TEXT NOT NULL DEFAULT 'detected',
  primary_mag REAL NOT NULL DEFAULT 0,
  primary_type TEXT NOT NULL DEFAULT '',
  revision INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  velocity_model_id INTEGER REFERENCES velocity_models(id)
);
CREATE TABLE IF NOT EXISTS phase_arrivals (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  event_id INTEGER NOT NULL REFERENCES events(id),
  station_code TEXT NOT NULL,
  phase TEXT NOT NULL,
  arrival_time TEXT NOT NULL,
  first_motion TEXT NOT NULL DEFAULT 'none',
  amplitude_mm REAL NOT NULL DEFAULT 0,
  period_s REAL NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_arrivals_event ON phase_arrivals(event_id);
CREATE TABLE IF NOT EXISTS location_results (
  event_id INTEGER PRIMARY KEY REFERENCES events(id),
  lat REAL NOT NULL,
  lon REAL NOT NULL,
  depth_km REAL NOT NULL,
  origin_time TEXT NOT NULL,
  rms REAL NOT NULL,
  gap REAL NOT NULL,
  n_stations INTEGER NOT NULL,
  method TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS location_residuals (
  event_id INTEGER NOT NULL REFERENCES events(id),
  ord INTEGER NOT NULL,
  station TEXT NOT NULL,
  phase TEXT NOT NULL,
  residual REAL NOT NULL,
  distance REAL NOT NULL,
  azimuth REAL NOT NULL,
  PRIMARY KEY (event_id, ord)
);
CREATE TABLE IF NOT EXISTS magnitudes (
  event_id INTEGER NOT NULL REFERENCES events(id),
  type TEXT NOT NULL,
  value REAL NOT NULL,
  n_stations INTEGER NOT NULL,
  stddev REAL NOT NULL,
  is_primary INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (event_id, type)
);
CREATE TABLE IF NOT EXISTS quick_reports (
  event_id INTEGER NOT NULL REFERENCES events(id),
  status TEXT NOT NULL,
  release_kind TEXT NOT NULL,
  released_at TEXT NOT NULL,
  body TEXT NOT NULL,
  prior_revision INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (event_id, prior_revision)
);
CREATE TABLE IF NOT EXISTS focal_mechanisms (
  event_id INTEGER PRIMARY KEY REFERENCES events(id),
  strike REAL NOT NULL,
  dip REAL NOT NULL,
  rake REAL NOT NULL,
  n_polarity INTEGER NOT NULL,
  n_consistent INTEGER NOT NULL,
  fault_area_m2 REAL NOT NULL DEFAULT 0,
  slip_m REAL NOT NULL DEFAULT 0,
  m0 REAL NOT NULL DEFAULT 0,
  mw REAL NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  t_azimuth REAL NOT NULL,
  t_plunge REAL NOT NULL,
  b_azimuth REAL NOT NULL,
  b_plunge REAL NOT NULL,
  p_azimuth REAL NOT NULL,
  p_plunge REAL NOT NULL
);
CREATE TABLE IF NOT EXISTS aftershock_sequences (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  mainshock_id INTEGER NOT NULL REFERENCES events(id),
  window_days INTEGER NOT NULL,
  radius_km REAL NOT NULL,
  mag_floor REAL NOT NULL,
  b_value REAL NOT NULL DEFAULT 0,
  a_value REAL NOT NULL DEFAULT 0,
  seq_type TEXT NOT NULL DEFAULT 'isolated',
  status TEXT NOT NULL DEFAULT 'open'
);
CREATE TABLE IF NOT EXISTS aftershock_members (
  seq_id INTEGER NOT NULL REFERENCES aftershock_sequences(id),
  event_id INTEGER NOT NULL REFERENCES events(id),
  PRIMARY KEY (seq_id, event_id)
);
CREATE TABLE IF NOT EXISTS alarms (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  event_id INTEGER,
  seq_id INTEGER,
  type TEXT NOT NULL,
  message TEXT NOT NULL,
  ts TEXT NOT NULL,
  resolved INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS reconcile_log (
  event_id INTEGER PRIMARY KEY REFERENCES events(id),
  stored_lat REAL NOT NULL,
  stored_lon REAL NOT NULL,
  stored_depth REAL NOT NULL,
  stored_origin_time TEXT NOT NULL,
  recomputed_lat REAL NOT NULL,
  recomputed_lon REAL NOT NULL,
  recomputed_depth REAL NOT NULL,
  recomputed_origin_time TEXT NOT NULL,
  drift_km REAL NOT NULL,
  status TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS station_quality (
  event_id INTEGER NOT NULL REFERENCES events(id),
  station_code TEXT NOT NULL,
  pick_count INTEGER NOT NULL,
  mean_residual REAL NOT NULL,
  coverage_score REAL NOT NULL,
  health_score REAL NOT NULL,
  band TEXT NOT NULL,
  reason TEXT NOT NULL,
  assessed_at TEXT NOT NULL,
  PRIMARY KEY (event_id, station_code)
);
CREATE TABLE IF NOT EXISTS event_archives (
  event_id INTEGER PRIMARY KEY REFERENCES events(id),
  prior_status TEXT NOT NULL,
  reason TEXT NOT NULL,
  archived_at TEXT NOT NULL,
  restored_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
`

// Ensure domain import is used (compiler guard — the store references domain
// types in the CRUD files).
var _ = domain.PhaseP

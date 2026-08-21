package store

import "database/sql"

// ResetAll wipes all business tables (used by --smoke-test / admin reset).
func (s *Store) ResetAll() error {
	return s.InTx(func(tx *sql.Tx) error {
		for _, t := range []string{
			"alarms", "station_quality", "event_archives", "reconcile_log", "aftershock_members", "aftershock_sequences",
			"focal_mechanisms", "quick_reports", "magnitudes", "location_residuals",
			"location_results", "phase_arrivals", "events", "velocity_layers",
			"velocity_models", "stations", "networks",
		} {
			if _, err := tx.Exec("DELETE FROM " + t); err != nil {
				return err
			}
		}
		// Reset autoincrement sequences for deterministic ids in tests.
		for _, t := range []string{"networks", "stations", "velocity_models", "events", "aftershock_sequences", "alarms"} {
			if _, err := tx.Exec("DELETE FROM sqlite_sequence WHERE name=?", t); err != nil {
				return err
			}
		}
		return nil
	})
}

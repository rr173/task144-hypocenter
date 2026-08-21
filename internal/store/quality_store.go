package store

import (
	"database/sql"
	"errors"

	"task144-hypocenter/internal/domain"
)

// ReplaceStationQuality atomically replaces the latest quality snapshot for
// an event. A new locator run can therefore never leave stale station rows.
func (s *Store) ReplaceStationQuality(tx *sql.Tx, eventID int, items []domain.StationQuality) error {
	if _, err := tx.Exec(`DELETE FROM station_quality WHERE event_id=?`, eventID); err != nil {
		return err
	}
	for _, item := range items {
		if _, err := tx.Exec(`INSERT INTO station_quality(event_id, station_code, pick_count, mean_residual, coverage_score, health_score, band, reason, assessed_at)
VALUES(?,?,?,?,?,?,?,?,?)`, item.EventID, item.StationCode, item.PickCount, item.MeanResidual, item.CoverageScore, item.HealthScore, string(item.Band), item.Reason, item.AssessedAt); err != nil {
			return err
		}
	}
	return nil
}

// ListStationQuality reads the persisted station snapshot in deterministic
// station-code order so report output stays stable across a restart.
func (s *Store) ListStationQuality(tx *sql.Tx, eventID int) ([]domain.StationQuality, error) {
	rows, err := tx.Query(`SELECT event_id, station_code, pick_count, mean_residual, coverage_score, health_score, band, reason, assessed_at FROM station_quality WHERE event_id=? ORDER BY station_code`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.StationQuality{}
	for rows.Next() {
		var item domain.StationQuality
		var band string
		if err := rows.Scan(&item.EventID, &item.StationCode, &item.PickCount, &item.MeanResidual, &item.CoverageScore, &item.HealthScore, &band, &item.Reason, &item.AssessedAt); err != nil {
			return nil, err
		}
		item.Band = domain.QualityBand(band)
		items = append(items, item)
	}
	return items, rows.Err()
}

// SaveArchive stores the previous status only once; repeated archive requests
// preserve the first recoverable lifecycle point instead of overwriting it.
func (s *Store) SaveArchive(tx *sql.Tx, record domain.ArchiveRecord) error {
	_, err := tx.Exec(`INSERT INTO event_archives(event_id, prior_status, reason, archived_at, restored_at) VALUES(?,?,?,?,?)
ON CONFLICT(event_id) DO UPDATE SET reason=excluded.reason, archived_at=excluded.archived_at, restored_at=''`, record.EventID, string(record.PriorStatus), record.Reason, record.ArchivedAt, record.RestoredAt)
	return err
}

// GetArchive returns a persisted archive record for one event.
func (s *Store) GetArchive(tx *sql.Tx, eventID int) (domain.ArchiveRecord, error) {
	row := tx.QueryRow(`SELECT event_id, prior_status, reason, archived_at, restored_at FROM event_archives WHERE event_id=?`, eventID)
	var record domain.ArchiveRecord
	var status string
	if err := row.Scan(&record.EventID, &status, &record.Reason, &record.ArchivedAt, &record.RestoredAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ArchiveRecord{}, ErrNotFound
		}
		return domain.ArchiveRecord{}, err
	}
	record.PriorStatus = domain.EventStatus(status)
	return record, nil
}

// MarkArchiveRestored records when an operator restores a catalog event.
func (s *Store) MarkArchiveRestored(tx *sql.Tx, eventID int, restoredAt string) error {
	res, err := tx.Exec(`UPDATE event_archives SET restored_at=? WHERE event_id=?`, restoredAt, eventID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

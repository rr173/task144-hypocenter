package store

import (
	"database/sql"
	"errors"
	"fmt"

	"task144-hypocenter/internal/domain"
)

// --- Quick reports ---

// SaveQuickReport inserts a quick report row for an event (keyed by prior_revision).
func (s *Store) SaveQuickReport(tx *sql.Tx, qr domain.QuickReport) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO quick_reports(event_id, status, release_kind, released_at, body, prior_revision)
VALUES(?,?,?,?,?,?)`,
		qr.EventID, string(qr.Status), string(qr.ReleaseKind), qr.ReleasedAt, qr.Body, qr.PriorRevision)
	return err
}

// LatestQuickReport returns the most recent quick report for an event.
func (s *Store) LatestQuickReport(tx *sql.Tx, eventID int) (domain.QuickReport, error) {
	row := tx.QueryRow(`SELECT event_id, status, release_kind, released_at, body, prior_revision FROM quick_reports WHERE event_id=? ORDER BY prior_revision DESC LIMIT 1`, eventID)
	var qr domain.QuickReport
	var status, kind string
	if err := row.Scan(&qr.EventID, &status, &kind, &qr.ReleasedAt, &qr.Body, &qr.PriorRevision); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.QuickReport{}, ErrNotFound
		}
		return domain.QuickReport{}, err
	}
	qr.Status = domain.ReportStatus(status)
	qr.ReleaseKind = domain.ReleaseKind(kind)
	return qr, nil
}

// --- Focal mechanism ---

// SaveFocalMechanism replaces the focal mechanism for an event.
func (s *Store) SaveFocalMechanism(tx *sql.Tx, fm domain.FocalMechanism) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO focal_mechanisms(event_id, strike, dip, rake, n_polarity, n_consistent,
fault_area_m2, slip_m, m0, mw, status, t_azimuth, t_plunge, b_azimuth, b_plunge, p_azimuth, p_plunge)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		fm.EventID, fm.Strike, fm.Dip, fm.Rake, fm.NPolarity, fm.NConsistent,
		fm.FaultAreaM2, fm.SlipM, fm.M0, fm.Mw, string(fm.Status),
		fm.TAxisAzimuth, fm.TAxisPlunge, fm.BAxisAzimuth, fm.BAxisPlunge, fm.PAxisAzimuth, fm.PAxisPlunge)
	return err
}

// SetFocalStatus updates only the status of a focal mechanism.
func (s *Store) SetFocalStatus(tx *sql.Tx, eventID int, status domain.MechanismStatus) error {
	res, err := tx.Exec(`UPDATE focal_mechanisms SET status=? WHERE event_id=?`, string(status), eventID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetFocalMechanism returns the stored mechanism for an event.
func (s *Store) GetFocalMechanism(tx *sql.Tx, eventID int) (domain.FocalMechanism, error) {
	row := tx.QueryRow(`SELECT event_id, strike, dip, rake, n_polarity, n_consistent, fault_area_m2, slip_m, m0, mw, status,
t_azimuth, t_plunge, b_azimuth, b_plunge, p_azimuth, p_plunge FROM focal_mechanisms WHERE event_id=?`, eventID)
	var fm domain.FocalMechanism
	var status string
	if err := row.Scan(&fm.EventID, &fm.Strike, &fm.Dip, &fm.Rake, &fm.NPolarity, &fm.NConsistent, &fm.FaultAreaM2, &fm.SlipM, &fm.M0, &fm.Mw, &status,
		&fm.TAxisAzimuth, &fm.TAxisPlunge, &fm.BAxisAzimuth, &fm.BAxisPlunge, &fm.PAxisAzimuth, &fm.PAxisPlunge); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.FocalMechanism{}, ErrNotFound
		}
		return domain.FocalMechanism{}, err
	}
	fm.Status = domain.MechanismStatus(status)
	return fm, nil
}

// --- Aftershock sequences ---

// CreateSequence inserts a sequence header and returns its id.
func (s *Store) CreateSequence(tx *sql.Tx, seq domain.AftershockSequence) (int, error) {
	res, err := tx.Exec(`INSERT INTO aftershock_sequences(mainshock_id, window_days, radius_km, mag_floor, b_value, a_value, seq_type, status)
VALUES(?,?,?,?,?,?,?,?)`,
		seq.MainshockID, seq.WindowDays, seq.RadiusKm, seq.MagFloor, seq.BValue, seq.AValue, string(seq.SeqType), string(seq.Status))
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for _, eid := range seq.AftershockIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO aftershock_members(seq_id, event_id) VALUES(?,?)`, id, eid); err != nil {
			return 0, err
		}
	}
	return int(id), nil
}

// UpdateSequence writes b/a/type/status back.
func (s *Store) UpdateSequence(tx *sql.Tx, id int, b, a float64, seqType domain.SequenceType, status domain.SequenceStatus) error {
	_, err := tx.Exec(`UPDATE aftershock_sequences SET b_value=?, a_value=?, seq_type=?, status=? WHERE id=?`,
		b, a, string(seqType), string(status), id)
	return err
}

// GetSequence returns a sequence + its aftershock ids.
func (s *Store) GetSequence(tx *sql.Tx, id int) (domain.AftershockSequence, error) {
	row := tx.QueryRow(`SELECT id, mainshock_id, window_days, radius_km, mag_floor, b_value, a_value, seq_type, status FROM aftershock_sequences WHERE id=?`, id)
	var seq domain.AftershockSequence
	var st, sk string
	if err := row.Scan(&seq.ID, &seq.MainshockID, &seq.WindowDays, &seq.RadiusKm, &seq.MagFloor, &seq.BValue, &seq.AValue, &st, &sk); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AftershockSequence{}, ErrNotFound
		}
		return domain.AftershockSequence{}, err
	}
	seq.SeqType = domain.SequenceType(st)
	seq.Status = domain.SequenceStatus(sk)
	rows, err := tx.Query(`SELECT event_id FROM aftershock_members WHERE seq_id=?`, id)
	if err != nil {
		return seq, err
	}
	defer rows.Close()
	for rows.Next() {
		var eid int
		if err := rows.Scan(&eid); err != nil {
			return seq, err
		}
		seq.AftershockIDs = append(seq.AftershockIDs, eid)
	}
	return seq, rows.Err()
}

// --- Alarms ---

// AddAlarm inserts an alarm.
func (s *Store) AddAlarm(tx *sql.Tx, eventID, seqID int, typ domain.AlarmType, message, ts string) error {
	_, err := tx.Exec(`INSERT INTO alarms(event_id, seq_id, type, message, ts, resolved) VALUES(?,?,?,?,?,0)`,
		nullInt(eventID), nullInt(seqID), string(typ), message, ts)
	return err
}

// ListAlarms returns alarms optionally filtered by event.
func (s *Store) ListAlarms(eventID int) ([]domain.Alarm, error) {
	q := `SELECT id, event_id, seq_id, type, message, ts, resolved FROM alarms`
	args := []any{}
	if eventID > 0 {
		q += ` WHERE event_id=?`
		args = append(args, eventID)
	}
	q += ` ORDER BY id`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Alarm
	for rows.Next() {
		var a domain.Alarm
		var typ string
		var eventID, seqID sql.NullInt64
		var resolved int
		if err := rows.Scan(&a.ID, &eventID, &seqID, &typ, &a.Message, &a.Timestamp, &resolved); err != nil {
			return nil, err
		}
		a.EventID = int(eventID.Int64)
		a.SeqID = int(seqID.Int64)
		a.Type = domain.AlarmType(typ)
		a.Resolved = resolved != 0
		out = append(out, a)
	}
	return out, rows.Err()
}

// ResolveAlarm marks an alarm resolved.
func (s *Store) ResolveAlarm(tx *sql.Tx, id int) error {
	res, err := tx.Exec(`UPDATE alarms SET resolved=1 WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Reconcile log ---

// SaveReconcile writes a reconcile record (replace).
func (s *Store) SaveReconcile(tx *sql.Tx, rec domain.ReconcileRecord) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO reconcile_log(event_id, stored_lat, stored_lon, stored_depth, stored_origin_time,
recomputed_lat, recomputed_lon, recomputed_depth, recomputed_origin_time, drift_km, status)
VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		rec.EventID, rec.StoredLat, rec.StoredLon, rec.StoredDepth, rec.StoredOriginTime,
		rec.RecomputedLat, rec.RecomputedLon, rec.RecomputedDepth, rec.RecomputedOrigin, rec.DriftKm, rec.Status)
	return err
}

// ListReconcile returns all reconcile records.
func (s *Store) ListReconcile() ([]domain.ReconcileRecord, error) {
	rows, err := s.db.Query(`SELECT event_id, stored_lat, stored_lon, stored_depth, stored_origin_time, recomputed_lat, recomputed_lon, recomputed_depth, recomputed_origin_time, drift_km, status FROM reconcile_log ORDER BY event_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReconcileRecord
	for rows.Next() {
		var r domain.ReconcileRecord
		if err := rows.Scan(&r.EventID, &r.StoredLat, &r.StoredLon, &r.StoredDepth, &r.StoredOriginTime,
			&r.RecomputedLat, &r.RecomputedLon, &r.RecomputedDepth, &r.RecomputedOrigin, &r.DriftKm, &r.Status); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListEventIDs returns all event ids (for reconcile).
func (s *Store) ListEventIDs(tx *sql.Tx) ([]int, error) {
	rows, err := tx.Query(`SELECT id FROM events ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// --- helpers ---

func nullInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}

var _ = fmt.Sprintf

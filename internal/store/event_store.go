package store

import (
	"database/sql"
	"errors"
	"fmt"

	"task144-hypocenter/internal/domain"
)

// ErrNotFound is returned when a lookup misses.
var ErrNotFound = errors.New("not found")

// --- Events ---

// CreateEvent inserts an event with the given origin/depth and returns its id.
func (s *Store) CreateEvent(tx *sql.Tx, e domain.SeismicEvent) (int, error) {
	res, err := tx.Exec(`INSERT INTO events(origin_time, lat, lon, depth_km, status, primary_mag, primary_type, revision, created_at)
VALUES(?,?,?,?,?,?,?,?,?)`,
		e.OriginTime, e.Lat, e.Lon, e.DepthKm, string(e.Status), e.PrimaryMag, string(e.PrimaryType), e.Revision, e.CreatedAt)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

// GetEvent fetches an event by id.
func (s *Store) GetEvent(tx *sql.Tx, id int) (domain.SeismicEvent, error) {
	row := tx.QueryRow(`SELECT id, origin_time, lat, lon, depth_km, status, primary_mag, primary_type, revision, created_at FROM events WHERE id=?`, id)
	var e domain.SeismicEvent
	var status, ptype string
	if err := row.Scan(&e.ID, &e.OriginTime, &e.Lat, &e.Lon, &e.DepthKm, &status, &e.PrimaryMag, &ptype, &e.Revision, &e.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.SeismicEvent{}, ErrNotFound
		}
		return domain.SeismicEvent{}, err
	}
	e.Status = domain.EventStatus(status)
	e.PrimaryType = domain.MagType(ptype)
	return e, nil
}

// UpdateEventLocation writes the located hypocentre back to the events row.
func (s *Store) UpdateEventLocation(tx *sql.Tx, id int, lat, lon, depth float64, originTime string, status domain.EventStatus) error {
	_, err := tx.Exec(`UPDATE events SET lat=?, lon=?, depth_km=?, origin_time=?, status=? WHERE id=?`,
		lat, lon, depth, originTime, string(status), id)
	return err
}

// SetEventMagnitude sets the primary magnitude + type on the event and status.
func (s *Store) SetEventMagnitude(tx *sql.Tx, id int, mag float64, mtype domain.MagType, status domain.EventStatus) error {
	_, err := tx.Exec(`UPDATE events SET primary_mag=?, primary_type=?, status=? WHERE id=?`,
		mag, string(mtype), string(status), id)
	return err
}

// SetEventStatus updates only the status column.
func (s *Store) SetEventStatus(tx *sql.Tx, id int, status domain.EventStatus) error {
	_, err := tx.Exec(`UPDATE events SET status=? WHERE id=?`, string(status), id)
	return err
}

// BumpRevision increments the revision counter (used on revise/finalize).
func (s *Store) BumpRevision(tx *sql.Tx, id int) error {
	_, err := tx.Exec(`UPDATE events SET revision = revision + 1 WHERE id=?`, id)
	return err
}

// ListEvents returns events optionally filtered by time range and magnitude.
func (s *Store) ListEvents(fromISO, toISO string, minMag float64, limit int) ([]domain.SeismicEvent, error) {
	q := `SELECT id, origin_time, lat, lon, depth_km, status, primary_mag, primary_type, revision, created_at FROM events WHERE 1=1`
	args := []any{}
	if fromISO != "" {
		q += ` AND origin_time >= ?`
		args = append(args, fromISO)
	}
	if toISO != "" {
		q += ` AND origin_time <= ?`
		args = append(args, toISO)
	}
	if minMag > 0 {
		q += ` AND primary_mag >= ?`
		args = append(args, minMag)
	}
	q += ` ORDER BY origin_time DESC`
	if limit > 0 {
		q += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.SeismicEvent
	for rows.Next() {
		var e domain.SeismicEvent
		var status, ptype string
		if err := rows.Scan(&e.ID, &e.OriginTime, &e.Lat, &e.Lon, &e.DepthKm, &status, &e.PrimaryMag, &ptype, &e.Revision, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Status = domain.EventStatus(status)
		e.PrimaryType = domain.MagType(ptype)
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- Phase arrivals ---

// AddArrivals inserts a batch of phase arrivals for one event.
func (s *Store) AddArrivals(tx *sql.Tx, eventID int, arrivals []domain.PhaseArrival) error {
	for _, a := range arrivals {
		_, err := tx.Exec(`INSERT INTO phase_arrivals(event_id, station_code, phase, arrival_time, first_motion, amplitude_mm, period_s)
VALUES(?,?,?,?,?,?,?)`,
			eventID, a.StationCode, string(a.Phase), a.ArrivalTime, string(a.FirstMotion), a.AmplitudeMM, a.PeriodS)
		if err != nil {
			return err
		}
	}
	return nil
}

// ArrivalsForEvent returns all arrivals for an event (tx-scoped).
func (s *Store) ArrivalsForEvent(tx *sql.Tx, eventID int) ([]domain.PhaseArrival, error) {
	rows, err := tx.Query(`SELECT id, event_id, station_code, phase, arrival_time, first_motion, amplitude_mm, period_s
FROM phase_arrivals WHERE event_id=? ORDER BY id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PhaseArrival
	for rows.Next() {
		var a domain.PhaseArrival
		var phase, motion string
		if err := rows.Scan(&a.ID, &a.EventID, &a.StationCode, &phase, &a.ArrivalTime, &motion, &a.AmplitudeMM, &a.PeriodS); err != nil {
			return nil, err
		}
		a.Phase = domain.PhaseName(phase)
		a.FirstMotion = domain.FirstMotion(motion)
		out = append(out, a)
	}
	return out, rows.Err()
}

// --- Location results ---

// SaveLocation writes the location result + residuals (replacing any prior).
func (s *Store) SaveLocation(tx *sql.Tx, lr domain.LocationResult) error {
	if _, err := tx.Exec(`DELETE FROM location_residuals WHERE event_id=?`, lr.EventID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO location_results(event_id, lat, lon, depth_km, origin_time, rms, gap, n_stations, method)
VALUES(?,?,?,?,?,?,?,?,?)`,
		lr.EventID, lr.Lat, lr.Lon, lr.DepthKm, lr.OriginTime, lr.RMS, lr.Gap, lr.NStations, string(lr.Method)); err != nil {
		return err
	}
	for i, r := range lr.Residuals {
		if _, err := tx.Exec(`INSERT INTO location_residuals(event_id, ord, station, phase, residual, distance, azimuth) VALUES(?,?,?,?,?,?,?)`,
			lr.EventID, i, r.Station, string(r.Phase), r.Residual, r.Distance, r.Azimuth); err != nil {
			return err
		}
	}
	return nil
}

// GetLocation returns the stored location result for an event.
func (s *Store) GetLocation(tx *sql.Tx, eventID int) (domain.LocationResult, error) {
	row := tx.QueryRow(`SELECT event_id, lat, lon, depth_km, origin_time, rms, gap, n_stations, method FROM location_results WHERE event_id=?`, eventID)
	var lr domain.LocationResult
	var method string
	if err := row.Scan(&lr.EventID, &lr.Lat, &lr.Lon, &lr.DepthKm, &lr.OriginTime, &lr.RMS, &lr.Gap, &lr.NStations, &method); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.LocationResult{}, ErrNotFound
		}
		return domain.LocationResult{}, err
	}
	lr.Method = domain.LocationMethod(method)
	rows, err := tx.Query(`SELECT station, phase, residual, distance, azimuth FROM location_residuals WHERE event_id=? ORDER BY ord`, eventID)
	if err != nil {
		return lr, err
	}
	defer rows.Close()
	for rows.Next() {
		var r domain.StationResidual
		var phase string
		if err := rows.Scan(&r.Station, &phase, &r.Residual, &r.Distance, &r.Azimuth); err != nil {
			return lr, err
		}
		r.Phase = domain.PhaseName(phase)
		lr.Residuals = append(lr.Residuals, r)
	}
	return lr, rows.Err()
}

// --- Magnitudes ---

// SaveMagnitudes replaces all magnitude estimates for an event.
func (s *Store) SaveMagnitudes(tx *sql.Tx, eventID int, mags []domain.Magnitude, primaryType domain.MagType) error {
	if _, err := tx.Exec(`DELETE FROM magnitudes WHERE event_id=?`, eventID); err != nil {
		return err
	}
	for _, m := range mags {
		isPrimary := 0
		if m.Type == primaryType {
			isPrimary = 1
		}
		if _, err := tx.Exec(`INSERT INTO magnitudes(event_id, type, value, n_stations, stddev, is_primary) VALUES(?,?,?,?,?,?)`,
			eventID, string(m.Type), m.Value, m.NStations, m.Stddev, isPrimary); err != nil {
			return err
		}
	}
	return nil
}

// GetMagnitudes returns the magnitude estimates for an event.
func (s *Store) GetMagnitudes(tx *sql.Tx, eventID int) ([]domain.Magnitude, error) {
	rows, err := tx.Query(`SELECT type, value, n_stations, stddev, is_primary FROM magnitudes WHERE event_id=?`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Magnitude
	for rows.Next() {
		var m domain.Magnitude
		var typ string
		var isPrimary int
		if err := rows.Scan(&typ, &m.Value, &m.NStations, &m.Stddev, &isPrimary); err != nil {
			return nil, err
		}
		m.Type = domain.MagType(typ)
		m.IsPrimary = isPrimary != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

var _ = fmt.Sprintf

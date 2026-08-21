package store

import (
	"database/sql"
	"errors"
	"fmt"

	"task144-hypocenter/internal/domain"
)

// --- Networks ---

// CreateNetwork inserts a network and returns its id.
func (s *Store) CreateNetwork(tx *sql.Tx, code, name string) (int, error) {
	res, err := tx.Exec(`INSERT INTO networks(code, name) VALUES(?, ?)`, code, name)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

// GetNetworkByCode fetches a network by its code.
func (s *Store) GetNetworkByCode(tx *sql.Tx, code string) (domain.Network, error) {
	row := tx.QueryRow(`SELECT id, code, name FROM networks WHERE code=?`, code)
	var n domain.Network
	if err := row.Scan(&n.ID, &n.Code, &n.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Network{}, ErrNotFound
		}
		return domain.Network{}, err
	}
	return n, nil
}

// ListNetworks returns all networks.
func (s *Store) ListNetworks() ([]domain.Network, error) {
	rows, err := s.db.Query(`SELECT id, code, name FROM networks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Network
	for rows.Next() {
		var n domain.Network
		if err := rows.Scan(&n.ID, &n.Code, &n.Name); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// --- Stations ---

// CreateStation inserts a station.
func (s *Store) CreateStation(tx *sql.Tx, st domain.Station) error {
	on := 0
	if st.Online {
		on = 1
	}
	_, err := tx.Exec(`INSERT INTO stations(network_id, code, lat, lon, elevation_m, type, sensitivity, online)
VALUES(?,?,?,?,?,?,?,?)`,
		st.NetworkID, st.Code, st.Lat, st.Lon, st.ElevationM, st.Type, st.Sensitivity, on)
	return err
}

// UpdateStation marks a station online/offline (and sensitivity).
func (s *Store) UpdateStation(tx *sql.Tx, code string, online bool, sensitivity float64) error {
	on := 0
	if online {
		on = 1
	}
	res, err := tx.Exec(`UPDATE stations SET online=?, sensitivity=? WHERE code=?`, on, sensitivity, code)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetStationByCode fetches a station by code (tx-scoped).
func (s *Store) GetStationByCode(tx *sql.Tx, code string) (domain.Station, error) {
	row := tx.QueryRow(`SELECT id, network_id, code, lat, lon, elevation_m, type, sensitivity, online FROM stations WHERE code=?`, code)
	var st domain.Station
	var on int
	if err := row.Scan(&st.ID, &st.NetworkID, &st.Code, &st.Lat, &st.Lon, &st.ElevationM, &st.Type, &st.Sensitivity, &on); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Station{}, ErrNotFound
		}
		return domain.Station{}, err
	}
	st.Online = on != 0
	return st, nil
}

// ListStations returns stations optionally filtered by network.
func (s *Store) ListStations(networkID int) ([]domain.Station, error) {
	q := `SELECT id, network_id, code, lat, lon, elevation_m, type, sensitivity, online FROM stations`
	args := []any{}
	if networkID > 0 {
		q += ` WHERE network_id=?`
		args = append(args, networkID)
	}
	q += ` ORDER BY id`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Station
	for rows.Next() {
		var st domain.Station
		var on int
		if err := rows.Scan(&st.ID, &st.NetworkID, &st.Code, &st.Lat, &st.Lon, &st.ElevationM, &st.Type, &st.Sensitivity, &on); err != nil {
			return nil, err
		}
		st.Online = on != 0
		out = append(out, st)
	}
	return out, rows.Err()
}

// AllStationsTx returns all stations inside a transaction.
func (s *Store) AllStationsTx(tx *sql.Tx) (map[string]domain.Station, error) {
	rows, err := tx.Query(`SELECT id, network_id, code, lat, lon, elevation_m, type, sensitivity, online FROM stations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]domain.Station{}
	for rows.Next() {
		var st domain.Station
		var on int
		if err := rows.Scan(&st.ID, &st.NetworkID, &st.Code, &st.Lat, &st.Lon, &st.ElevationM, &st.Type, &st.Sensitivity, &on); err != nil {
			return nil, err
		}
		st.Online = on != 0
		out[st.Code] = st
	}
	return out, rows.Err()
}

// --- Velocity models ---

// CreateVelocityModel inserts a model + its layers; returns id.
func (s *Store) CreateVelocityModel(tx *sql.Tx, name string, layers []domain.VelocityLayer) (int, error) {
	res, err := tx.Exec(`INSERT INTO velocity_models(name) VALUES(?)`, name)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for i, l := range layers {
		if _, err := tx.Exec(`INSERT INTO velocity_layers(model_id, ord, top_depth_km, vp, vs) VALUES(?,?,?,?,?)`,
			id, i, l.TopDepthKm, l.Vp, l.Vs); err != nil {
			return 0, err
		}
	}
	return int(id), nil
}

// GetVelocityModel fetches a model + layers.
func (s *Store) GetVelocityModel(tx *sql.Tx, id int) (domain.VelocityModel, error) {
	row := tx.QueryRow(`SELECT id, name FROM velocity_models WHERE id=?`, id)
	var m domain.VelocityModel
	if err := row.Scan(&m.ID, &m.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.VelocityModel{}, ErrNotFound
		}
		return domain.VelocityModel{}, err
	}
	rows, err := tx.Query(`SELECT top_depth_km, vp, vs FROM velocity_layers WHERE model_id=? ORDER BY ord`, id)
	if err != nil {
		return domain.VelocityModel{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var l domain.VelocityLayer
		if err := rows.Scan(&l.TopDepthKm, &l.Vp, &l.Vs); err != nil {
			return domain.VelocityModel{}, err
		}
		m.Layers = append(m.Layers, l)
	}
	return m, rows.Err()
}

// DefaultVelocityModelID returns the first model id (used as the default).
func (s *Store) DefaultVelocityModelID(tx *sql.Tx) (int, error) {
	row := tx.QueryRow(`SELECT id FROM velocity_models ORDER BY id LIMIT 1`)
	var id int
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return id, nil
}

// EnsureModelForEvent links an event to a velocity model.
func (s *Store) EnsureModelForEvent(tx *sql.Tx, eventID, modelID int) error {
	_, err := tx.Exec(`UPDATE events SET velocity_model_id=? WHERE id=?`, modelID, eventID)
	return err
}

// EventVelocityModelID returns the model linked to an event, falling back to the
// default model when the event has none linked.
func (s *Store) EventVelocityModelID(tx *sql.Tx, eventID int) (int, error) {
	row := tx.QueryRow(`SELECT velocity_model_id FROM events WHERE id=?`, eventID)
	var id sql.NullInt64
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	if id.Valid {
		return int(id.Int64), nil
	}
	return s.DefaultVelocityModelID(tx)
}

var _ = fmt.Sprintf

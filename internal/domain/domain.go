// Package domain holds the entity types, state constants and sentinel errors
// for the seismic-network hypocenter location / magnitude / focal-mechanism
// engine. Types here are pure data carriers with json tags so the HTTP layer,
// the store and the service share one shape.
package domain

// Network is a seismic monitoring network (a group of stations).
type Network struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// StationType describes a station's sensor class.
type StationType string

const (
	StationBroadband  StationType = "BB"     // 宽频带
	StationShortPeriod StationType = "SP"    // 短周期
	StationStrong     StationType = "strong" // 强震动
)

// Station is a single observation site.
type Station struct {
	ID         int         `json:"id"`
	NetworkID  int         `json:"network_id"`
	Code       string      `json:"code"`
	Lat        float64     `json:"lat"`        // degrees, [-90,90]
	Lon        float64     `json:"lon"`        // degrees, [-180,180]
	ElevationM float64     `json:"elevation_m"`
	Type       StationType `json:"type"`
	Sensitivity float64    `json:"sensitivity"`
	Online     bool        `json:"online"`
}

// VelocityLayer is one layer of a 1-D layered earth velocity model.
type VelocityLayer struct {
	TopDepthKm float64 `json:"top_depth_km"` // depth of the layer top (km)
	Vp         float64 `json:"vp"`            // P-wave speed (km/s)
	Vs         float64 `json:"vs"`            // S-wave speed (km/s)
}

// VelocityModel is a 1-D layered model used for travel-time computation.
type VelocityModel struct {
	ID        int            `json:"id"`
	Name      string         `json:"name"`
	Layers    []VelocityLayer `json:"layers"`
}

// EventStatus is the lifecycle state of a seismic event.
type EventStatus string

const (
	EventDetected      EventStatus = "detected"
	EventLocated       EventStatus = "located"
	EventMagnitudeSet  EventStatus = "magnitude_set"
	EventQuickReported EventStatus = "quick_reported"
	EventReviewed      EventStatus = "reviewed"
	EventFinalized     EventStatus = "finalized"
	EventArchived      EventStatus = "archived"
)

// SeismicEvent is one earthquake (or blast) under analysis.
type SeismicEvent struct {
	ID          int     `json:"id"`
	OriginTime  string  `json:"origin_time"`  // RFC3339, 发震时刻
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	DepthKm     float64 `json:"depth_km"`
	Status      EventStatus `json:"status"`
	PrimaryMag  float64 `json:"primary_mag"`  // 选定主导震级值
	PrimaryType MagType `json:"primary_type"` // 主导震级类型
	Revision    int     `json:"revision"`
	CreatedAt   string  `json:"created_at"`
}

// PhaseName names a seismic phase.
type PhaseName string

const (
	PhaseP PhaseName = "P"
	PhaseS PhaseName = "S"
)

// FirstMotion is the P-wave first-motion polarity.
type FirstMotion string

const (
	MotionUp     FirstMotion = "up"
	MotionDown   FirstMotion = "down"
	MotionNone   FirstMotion = "none"
)

// PhaseArrival is a picked phase arrival at one station for one event.
type PhaseArrival struct {
	ID          int64       `json:"id"`
	EventID     int         `json:"event_id"`
	StationCode string      `json:"station_code"`
	Phase       PhaseName   `json:"phase"`
	ArrivalTime string      `json:"arrival_time"` // RFC3339
	FirstMotion FirstMotion `json:"first_motion"`
	AmplitudeMM float64     `json:"amplitude_mm"` // horizontal ground displacement mm (ML)
	PeriodS     float64     `json:"period_s"`     // period seconds
}

// LocationMethod identifies how the hypocenter was obtained.
type LocationMethod string

const (
	LocInitial LocationMethod = "initial"
	LocGeiger  LocationMethod = "geiger"
)

// StationResidual is per-station travel-time residual.
type StationResidual struct {
	Station  string      `json:"station"`
	Phase    PhaseName   `json:"phase"`
	Residual float64     `json:"residual"` // observed - calculated, seconds
	Distance float64     `json:"distance"` // epicentral distance km
	Azimuth  float64     `json:"azimuth"`  // station→event azimuth deg
}

// LocationResult is the located hypocenter plus diagnostics.
type LocationResult struct {
	EventID     int               `json:"event_id"`
	Lat         float64           `json:"lat"`
	Lon         float64           `json:"lon"`
	DepthKm     float64           `json:"depth_km"`
	OriginTime  string            `json:"origin_time"`
	RMS         float64           `json:"rms"`         // root mean square residual s
	Gap         float64           `json:"gap"`         // max azimuthal gap deg
	NStations   int               `json:"n_stations"`
	Method      LocationMethod    `json:"method"`
	Residuals   []StationResidual `json:"residuals"`
}

// MagType names a magnitude scale.
type MagType string

const (
	MagML MagType = "ML" // local/Richter
	MagMb MagType = "mb" // body-wave
	MagMs MagType = "Ms" // surface-wave
	MagMw MagType = "Mw" // moment
)

// Magnitude is one magnitude estimate (one type, multi-station average).
type Magnitude struct {
	EventID   int     `json:"event_id"`
	Type      MagType `json:"type"`
	Value     float64 `json:"value"`
	NStations int     `json:"n_stations"`
	Stddev    float64 `json:"stddev"`
	IsPrimary bool    `json:"is_primary"`
}

// ReportStatus / ReleaseKind.
type ReportStatus string

const (
	ReportDraft        ReportStatus = "draft"
	ReportAutoReleased ReportStatus = "auto_released"
	ReportReviewed     ReportStatus = "reviewed"
	ReportCorrected    ReportStatus = "corrected"
	ReportSuperseded   ReportStatus = "superseded"
	ReportWithdrawn    ReportStatus = "withdrawn"
)

type ReleaseKind string

const (
	ReleaseAuto   ReleaseKind = "auto_C"
	ReleaseFormal ReleaseKind = "formal"
	ReleaseCorrect ReleaseKind = "correction"
)

// QuickReport is a rapid earthquake bulletin.
type QuickReport struct {
	EventID     int          `json:"event_id"`
	Status      ReportStatus `json:"status"`
	ReleaseKind ReleaseKind  `json:"release_kind"`
	ReleasedAt  string       `json:"released_at"`
	Body        string       `json:"body"`
	PriorRevision int        `json:"prior_revision"`
}

// MechanismStatus.
type MechanismStatus string

const (
	MechRequested MechanismStatus = "requested"
	MechComputed  MechanismStatus = "computed"
	MechReviewed  MechanismStatus = "reviewed"
	MechAccepted  MechanismStatus = "accepted"
	MechRejected  MechanismStatus = "rejected"
)

// FocalMechanism is the fault-plane solution (beachball) for an event.
type FocalMechanism struct {
	EventID      int     `json:"event_id"`
	Strike       float64 `json:"strike"`        // deg [0,360)
	Dip          float64 `json:"dip"`            // deg [0,90]
	Rake         float64 `json:"rake"`          // deg [-180,180)
	NPolarity    int     `json:"n_polarity"`     // participating stations
	NConsistent  int     `json:"n_consistent"`   // consistent stations
	FaultAreaM2  float64 `json:"fault_area_m2"`
	SlipM        float64 `json:"slip_m"`
	M0           float64 `json:"m0"`            // seismic moment N·m
	Mw           float64 `json:"mw"`
	Status       MechanismStatus `json:"status"`
	TAxisAzimuth float64 `json:"t_azimuth"`
	TAxisPlunge  float64 `json:"t_plunge"`
	BAxisAzimuth float64 `json:"b_azimuth"`
	BAxisPlunge  float64 `json:"b_plunge"`
	PAxisAzimuth float64 `json:"p_azimuth"`
	PAxisPlunge  float64 `json:"p_plunge"`
}

// SequenceType.
type SequenceType string

const (
	SeqMainshockAftershock SequenceType = "mainshock_aftershock"
	SeqSwarm               SequenceType = "swarm"
	SeqIsolated            SequenceType = "isolated"
)

// SequenceStatus.
type SequenceStatus string

const (
	SeqOpen     SequenceStatus = "open"
	SeqAnalyzed SequenceStatus = "analyzed"
	SeqClosed   SequenceStatus = "closed"
)

// AftershockSequence is a catalogued aftershock series.
type AftershockSequence struct {
	ID              int           `json:"id"`
	MainshockID     int           `json:"mainshock_id"`
	WindowDays      int           `json:"window_days"`
	RadiusKm        float64       `json:"radius_km"`
	MagFloor        float64       `json:"mag_floor"`
	BValue          float64       `json:"b_value"`
	AValue          float64       `json:"a_value"`
	SeqType         SequenceType  `json:"seq_type"`
	Status          SequenceStatus `json:"status"`
	AftershockIDs   []int         `json:"aftershock_ids"`
}

// AlarmType.
type AlarmType string

const (
	AlarmReconcileMismatch AlarmType = "reconcile_mismatch"
	AlarmInsufficientStations AlarmType = "insufficient_stations"
	AlarmHighGap            AlarmType = "high_gap"
	AlarmMagnitudeConflict  AlarmType = "magnitude_conflict"
	AlarmRuleViolation      AlarmType = "rule_violation"
)

// Alarm flags a problem needing human attention.
type Alarm struct {
	ID        int       `json:"id"`
	EventID   int       `json:"event_id"`
	SeqID     int       `json:"seq_id"`
	Type      AlarmType `json:"type"`
	Message   string    `json:"message"`
	Timestamp string    `json:"timestamp"`
	Resolved  bool      `json:"resolved"`
}

// ReconcileRecord captures a stored-vs-recomputed comparison for one event.
type ReconcileRecord struct {
	EventID          int     `json:"event_id"`
	StoredLat        float64 `json:"stored_lat"`
	StoredLon        float64 `json:"stored_lon"`
	StoredDepth      float64 `json:"stored_depth"`
	StoredOriginTime string  `json:"stored_origin_time"`
	RecomputedLat    float64 `json:"recomputed_lat"`
	RecomputedLon    float64 `json:"recomputed_lon"`
	RecomputedDepth  float64 `json:"recomputed_depth"`
	RecomputedOrigin string  `json:"recomputed_origin_time"`
	DriftKm          float64 `json:"drift_km"`
	Status           string  `json:"status"` // match / mismatch
}

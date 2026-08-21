package domain

// QualityBand is the operator-facing classification for one station's picks.
type QualityBand string

const (
	QualityExcellent QualityBand = "excellent"
	QualityUsable    QualityBand = "usable"
	QualityDegraded  QualityBand = "degraded"
	QualityOffline   QualityBand = "offline"
)

// StationQuality records a repeatable assessment of one station for an event.
// The values are stored with the event so later reports remain reproducible.
type StationQuality struct {
	EventID       int         `json:"event_id"`
	StationCode   string      `json:"station_code"`
	PickCount     int         `json:"pick_count"`
	MeanResidual  float64     `json:"mean_residual"`
	CoverageScore float64     `json:"coverage_score"`
	HealthScore   float64     `json:"health_score"`
	Band          QualityBand `json:"band"`
	Reason        string      `json:"reason"`
	AssessedAt    string      `json:"assessed_at"`
}

// EventQuality is the aggregate quality gate used before an automatic report.
type EventQuality struct {
	EventID       int              `json:"event_id"`
	Score         float64          `json:"score"`
	Band          QualityBand      `json:"band"`
	StationCount  int              `json:"station_count"`
	UsableCount   int              `json:"usable_count"`
	CoverageScore float64          `json:"coverage_score"`
	Reasons       []string         `json:"reasons"`
	Stations      []StationQuality `json:"stations"`
	AssessedAt    string           `json:"assessed_at"`
}

// ArchiveRecord preserves the prior lifecycle state when an event is archived.
type ArchiveRecord struct {
	EventID     int         `json:"event_id"`
	PriorStatus EventStatus `json:"prior_status"`
	Reason      string      `json:"reason"`
	ArchivedAt  string      `json:"archived_at"`
	RestoredAt  string      `json:"restored_at,omitempty"`
}

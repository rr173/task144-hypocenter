// Package httpapi wires the seismic-network services to HTTP routes. It owns
// the mux, the request/response JSON shape and the error→status mapping. The
// selfcheck smoke test and the production binary share the same mux via
// NewMux so a single code path is exercised end-to-end.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/service"
)

// Version is the API version, surfaced in the health check.
const Version = "v1.0.0"

// Services is the bundle of business services the handlers depend on.
type Services struct {
	Svc *service.Services
}

// NewMux builds the HTTP mux from services and an embedded frontend filesystem.
func NewMux(svc Services, frontend fs.FS) http.Handler {
	mux := http.NewServeMux()
	h := &handlers{svc: svc.Svc}

	// Networks & stations.
	mux.HandleFunc("POST /api/networks", h.createNetwork)
	mux.HandleFunc("GET /api/networks", h.listNetworks)
	mux.HandleFunc("POST /api/stations", h.createStation)
	mux.HandleFunc("GET /api/stations", h.listStations)
	mux.HandleFunc("PATCH /api/stations/{code}", h.updateStation)

	// Velocity models.
	mux.HandleFunc("POST /api/velocity-models", h.createVelocityModel)
	mux.HandleFunc("GET /api/velocity-models/{id}", h.getVelocityModel)

	// Events & arrivals.
	mux.HandleFunc("POST /api/events", h.createEvent)
	mux.HandleFunc("GET /api/events", h.listEvents)
	mux.HandleFunc("GET /api/events/{id}", h.getEvent)
	mux.HandleFunc("POST /api/events/{id}/arrivals", h.addArrivals)
	mux.HandleFunc("GET /api/events/{id}/arrivals", h.listArrivals)

	// Location.
	mux.HandleFunc("POST /api/events/{id}/locate", h.locate)
	mux.HandleFunc("GET /api/events/{id}/location", h.getLocation)
	mux.HandleFunc("POST /api/events/{id}/locate/refine", h.locateRefine)
	mux.HandleFunc("POST /api/events/{id}/quality", h.assessEventQuality)
	mux.HandleFunc("GET /api/events/{id}/quality", h.getEventQuality)

	// Magnitudes & quick reports.
	mux.HandleFunc("POST /api/events/{id}/magnitude", h.computeMagnitude)
	mux.HandleFunc("GET /api/events/{id}/magnitude", h.getMagnitudes)
	mux.HandleFunc("POST /api/events/{id}/quick-report", h.generateQuickReport)
	mux.HandleFunc("GET /api/events/{id}/quick-report", h.getQuickReport)
	mux.HandleFunc("POST /api/events/{id}/quick-report/revise", h.reviseQuickReport)

	// Focal mechanism.
	mux.HandleFunc("POST /api/events/{id}/focal-mechanism", h.solveFocal)
	mux.HandleFunc("GET /api/events/{id}/focal-mechanism", h.getFocal)
	mux.HandleFunc("POST /api/events/{id}/focal-mechanism/review", h.reviewFocal)

	// Aftershock sequences.
	mux.HandleFunc("POST /api/sequences", h.createSequence)
	mux.HandleFunc("GET /api/sequences/{id}", h.getSequence)
	mux.HandleFunc("POST /api/sequences/{id}/bvalue", h.recomputeBValue)

	// Finalize / catalog / reconcile / alarms / reports.
	mux.HandleFunc("POST /api/events/{id}/finalize", h.finalizeEvent)
	mux.HandleFunc("POST /api/events/{id}/archive", h.archiveEvent)
	mux.HandleFunc("POST /api/events/{id}/restore", h.restoreEvent)
	mux.HandleFunc("GET /api/events/{id}/archive", h.getArchive)
	mux.HandleFunc("GET /api/catalog", h.listEvents)
	mux.HandleFunc("POST /api/reconcile", h.reconcile)
	mux.HandleFunc("GET /api/alarms", h.listAlarms)
	mux.HandleFunc("GET /api/reports/event-summary/{id}", h.eventSummary)
	mux.HandleFunc("GET /api/health", health)

	// Admin reset (smoke / tests).
	mux.HandleFunc("POST /api/admin/reset", h.adminReset)

	// Frontend.
	if frontend != nil {
		mux.Handle("GET /", http.FileServer(http.FS(frontend)))
	}
	return mux
}

type handlers struct {
	svc *service.Services
}

// writeJSON writes value as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// readJSON decodes the request body into out.
func readJSON(r *http.Request, out any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("empty body")
		}
		return err
	}
	return nil
}

// statusForError maps domain errors to HTTP status codes.
func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrAlreadyFinalized),
		errors.Is(err, domain.ErrSequenceClosed):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrCausalityViolation):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInsufficientStations), errors.Is(err, domain.ErrHighAzimuthalGap),
		errors.Is(err, domain.ErrInsufficientPolarity), errors.Is(err, domain.ErrNotReviewed):
		return http.StatusUnprocessableEntity
	}
	if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "must be") {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// writeError writes an error response with the mapped status.
func writeError(w http.ResponseWriter, err error) {
	status := statusForError(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": Version})
}

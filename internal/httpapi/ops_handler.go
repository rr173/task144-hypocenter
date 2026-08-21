package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/service"
)

// --- sequences ---

type createSequenceReq struct {
	MainshockID int     `json:"mainshock_id"`
	WindowDays  int     `json:"window_days"`
	RadiusKm    float64 `json:"radius_km"`
	MagOffset   float64 `json:"mag_offset"`
}

func (h *handlers) createSequence(w http.ResponseWriter, r *http.Request) {
	var req createSequenceReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	seq, err := h.svc.CreateAftershockSequence(r.Context(), service.CreateSequenceRequest{
		MainshockID: req.MainshockID, WindowDays: req.WindowDays, RadiusKm: req.RadiusKm, MagOffset: req.MagOffset,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, seq)
}

func (h *handlers) getSequence(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	seq, err := h.svc.GetSequence(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seq)
}

func (h *handlers) recomputeBValue(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	seq, err := h.svc.RecomputeBValue(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seq)
}

// --- finalize / reconcile / alarms / reports / admin ---

func (h *handlers) finalizeEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	e, err := h.svc.FinalizeEvent(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *handlers) reconcile(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Reconcile().ReconcileAll(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handlers) listAlarms(w http.ResponseWriter, r *http.Request) {
	eventID, _ := strconv.Atoi(r.URL.Query().Get("event_id"))
	as, err := h.svc.ListAlarms(eventID)
	if err != nil {
		writeError(w, err)
		return
	}
	if as == nil {
		as = []domain.Alarm{}
	}
	writeJSON(w, http.StatusOK, as)
}

func (h *handlers) eventSummary(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	sum, err := h.svc.EventSummary(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (h *handlers) adminReset(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.AdminReset(); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

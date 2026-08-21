package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
)

// --- events & arrivals ---

type createEventReq struct {
	OriginTime string  `json:"origin_time"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	DepthKm    float64 `json:"depth_km"`
}

func (h *handlers) createEvent(w http.ResponseWriter, r *http.Request) {
	var req createEventReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	e, err := h.svc.CreateEvent(r.Context(), req.OriginTime, req.Lat, req.Lon, req.DepthKm)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (h *handlers) listEvents(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	minMag, _ := strconv.ParseFloat(r.URL.Query().Get("min_mag"), 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	es, err := h.svc.ListEvents(from, to, minMag, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	if es == nil {
		es = []domain.SeismicEvent{}
	}
	writeJSON(w, http.StatusOK, es)
}

func (h *handlers) getEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	e, err := h.svc.GetEvent(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

type addArrivalsReq struct {
	Arrivals []domain.PhaseArrival `json:"arrivals"`
}

func (h *handlers) addArrivals(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req addArrivalsReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.svc.AddArrivals(r.Context(), id, req.Arrivals); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"event_id": id, "count": len(req.Arrivals)})
}

func (h *handlers) listArrivals(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	as, err := h.svc.ArrivalsForEvent(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if as == nil {
		as = []domain.PhaseArrival{}
	}
	writeJSON(w, http.StatusOK, as)
}

// --- location ---

type locateReq struct {
	ModelID int `json:"model_id"`
}

func (h *handlers) locate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req locateReq
	_ = readJSON(r, &req)
	lr, definitive, err := h.svc.Locate(r.Context(), id, req.ModelID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"location":    lr,
		"definitive":  definitive,
	})
}

func (h *handlers) locateRefine(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req locateReq
	_ = readJSON(r, &req)
	lr, definitive, err := h.svc.LocateRefine(r.Context(), id, req.ModelID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"location":   lr,
		"definitive": definitive,
	})
}

func (h *handlers) getLocation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	lr, err := h.svc.GetLocation(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lr)
}

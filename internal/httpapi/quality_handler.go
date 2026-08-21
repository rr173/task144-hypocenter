package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
)

func (h *handlers) assessEventQuality(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	quality, err := h.svc.AssessEventQuality(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quality)
}

func (h *handlers) getEventQuality(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	quality, err := h.svc.GetEventQuality(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quality)
}

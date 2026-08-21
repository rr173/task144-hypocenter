package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
)

type archiveEventReq struct {
	Reason string `json:"reason"`
}

func (h *handlers) archiveEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req archiveEventReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	record, err := h.svc.ArchiveEvent(r.Context(), id, req.Reason)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (h *handlers) restoreEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	event, err := h.svc.RestoreEvent(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (h *handlers) getArchive(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	record, err := h.svc.GetArchive(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

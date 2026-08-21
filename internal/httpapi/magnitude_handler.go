package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
	"task144-hypocenter/internal/service"
)

// --- magnitudes ---

type computeMagnitudeReq struct {
	ModelID     int     `json:"model_id"`
	FaultAreaM2 float64 `json:"fault_area_m2"`
	SlipM       float64 `json:"slip_m"`
	BodyAmpUm   float64 `json:"body_amp_um"`
	SurfAmpUm   float64 `json:"surf_amp_um"`
}

func (h *handlers) computeMagnitude(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req computeMagnitudeReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	out, err := h.svc.ComputeMagnitudes(r.Context(), service.ComputeMagnitudeRequest{
		EventID: id, ModelID: req.ModelID, FaultAreaM2: req.FaultAreaM2, SlipM: req.SlipM,
		BodyAmpUm: req.BodyAmpUm, SurfAmpUm: req.SurfAmpUm,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handlers) getMagnitudes(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	ms, err := h.svc.GetMagnitudes(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if ms == nil {
		ms = []domain.Magnitude{}
	}
	writeJSON(w, http.StatusOK, ms)
}

// --- quick reports ---

func (h *handlers) generateQuickReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	qr, err := h.svc.GenerateQuickReport(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, qr)
}

func (h *handlers) getQuickReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	qr, err := h.svc.GetQuickReport(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, qr)
}

type reviseQuickReportReq struct {
	OriginTime string  `json:"origin_time"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	DepthKm    float64 `json:"depth_km"`
	Mag        float64 `json:"mag"`
}

func (h *handlers) reviseQuickReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req reviseQuickReportReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	qr, err := h.svc.ReviseQuickReport(r.Context(), id, req.OriginTime, req.Lat, req.Lon, req.DepthKm, req.Mag)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, qr)
}

// --- focal mechanism ---

type solveFocalReq struct {
	ModelID     int     `json:"model_id"`
	FaultAreaM2 float64 `json:"fault_area_m2"`
	SlipM       float64 `json:"slip_m"`
}

func (h *handlers) solveFocal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req solveFocalReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	fm, err := h.svc.SolveFocalMechanism(r.Context(), service.SolveFocalMechanismRequest{
		EventID: id, ModelID: req.ModelID, FaultAreaM2: req.FaultAreaM2, SlipM: req.SlipM,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fm)
}

func (h *handlers) getFocal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	fm, err := h.svc.GetFocalMechanism(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fm)
}

type reviewFocalReq struct {
	Accept bool `json:"accept"`
}

func (h *handlers) reviewFocal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	var req reviewFocalReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	fm, err := h.svc.ReviewFocalMechanism(r.Context(), id, req.Accept)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fm)
}

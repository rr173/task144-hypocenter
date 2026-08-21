package httpapi

import (
	"net/http"
	"strconv"

	"task144-hypocenter/internal/domain"
)

// --- networks & stations ---

type createNetworkReq struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (h *handlers) createNetwork(w http.ResponseWriter, r *http.Request) {
	var req createNetworkReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	net, err := h.svc.CreateNetwork(r.Context(), req.Code, req.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, net)
}

func (h *handlers) listNetworks(w http.ResponseWriter, r *http.Request) {
	nets, err := h.svc.ListNetworks()
	if err != nil {
		writeError(w, err)
		return
	}
	if nets == nil {
		nets = []domain.Network{}
	}
	writeJSON(w, http.StatusOK, nets)
}

func (h *handlers) createStation(w http.ResponseWriter, r *http.Request) {
	var st domain.Station
	if err := readJSON(r, &st); err != nil {
		writeError(w, err)
		return
	}
	if err := h.svc.CreateStation(r.Context(), st); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (h *handlers) listStations(w http.ResponseWriter, r *http.Request) {
	networkID, _ := strconv.Atoi(r.URL.Query().Get("network_id"))
	sts, err := h.svc.ListStations(networkID)
	if err != nil {
		writeError(w, err)
		return
	}
	if sts == nil {
		sts = []domain.Station{}
	}
	writeJSON(w, http.StatusOK, sts)
}

type updateStationReq struct {
	Online      bool    `json:"online"`
	Sensitivity float64 `json:"sensitivity"`
}

func (h *handlers) updateStation(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	var req updateStationReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.svc.UpdateStation(r.Context(), code, req.Online, req.Sensitivity); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// --- velocity models ---

type createVelocityModelReq struct {
	Name   string                  `json:"name"`
	Layers []domain.VelocityLayer  `json:"layers"`
}

func (h *handlers) createVelocityModel(w http.ResponseWriter, r *http.Request) {
	var req createVelocityModelReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	id, err := h.svc.CreateVelocityModel(r.Context(), req.Name, req.Layers)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (h *handlers) getVelocityModel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	m, err := h.svc.GetVelocityModel(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

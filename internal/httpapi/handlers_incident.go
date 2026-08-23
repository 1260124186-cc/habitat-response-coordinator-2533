package httpapi

import (
	"example.com/habitat-response-coordinator/internal/codec"
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
	"net/http"
)

type createRequest struct {
	ID       string         `json:"id"`
	Species  string         `json:"species"`
	Location string         `json:"location"`
	Severity model.Severity `json:"severity"`
	Summary  string         `json:"summary"`
}

func (s *Server) incidents(w http.ResponseWriter, r *http.Request) {
	if !codec.ReadMethod(w, r, http.MethodPost) {
		return
	}
	var req createRequest
	if err := codec.DecodeJSON(r, &req); err != nil {
		codec.WriteError(w, 400, "invalid_json", err.Error())
		return
	}
	incident, err := s.coordinator.RegisterIncident(model.Incident{ID: req.ID, Species: req.Species, Location: req.Location, Severity: req.Severity, Summary: req.Summary})
	if err != nil {
		err = fmt.Errorf("create incident: %v", err)
		status, code, msg := codec.MapError(err)
		codec.WriteError(w, status, code, msg)
		return
	}
	codec.WriteJSON(w, http.StatusCreated, incident)
}
func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	if !codec.ReadMethod(w, r, http.MethodGet) {
		return
	}
	items := s.coordinator.OpenIncidents()
	codec.WriteJSON(w, http.StatusOK, map[string]any{"incidents": items, "count": len(items)})
}

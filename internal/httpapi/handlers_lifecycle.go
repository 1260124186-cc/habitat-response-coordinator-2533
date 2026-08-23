package httpapi

import (
	"example.com/habitat-response-coordinator/internal/codec"
	"net/http"
	"strings"
)

type assignRequest struct {
	ResponderID string `json:"responder_id"`
}
type closeRequest struct {
	Resolution string `json:"resolution"`
}

func (s *Server) incidentByID(w http.ResponseWriter, r *http.Request) {
	tail := trimPath(r.URL.Path, "/v1/incidents/")
	parts := stringsSplit(tail)
	if len(parts) == 0 {
		codec.WriteError(w, 404, "not_found", "incident path is required")
		return
	}
	id := parts[0]
	if len(parts) == 1 {
		if !codec.ReadMethod(w, r, http.MethodGet) {
			return
		}
		detail, err := s.coordinator.Detail(id)
		if err != nil {
			status, code, msg := codec.MapError(err)
			codec.WriteError(w, status, code, msg)
			return
		}
		codec.WriteJSON(w, 200, detail)
		return
	}
	switch parts[1] {
	case "assign":
		s.assign(w, r, id)
	case "close":
		s.close(w, r, id)
	case "summary":
		s.summary(w, r, id)
	default:
		codec.WriteError(w, 404, "not_found", "unknown incident action")
	}
}
func stringsSplit(path string) []string {
	raw := strings.Split(path, "/")
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
func (s *Server) assign(w http.ResponseWriter, r *http.Request, id string) {
	if !codec.ReadMethod(w, r, http.MethodPost) {
		return
	}
	var req assignRequest
	if err := codec.DecodeJSON(r, &req); err != nil {
		codec.WriteError(w, 400, "invalid_json", err.Error())
		return
	}
	incident, assignment, err := s.coordinator.AssignIncident(id, req.ResponderID)
	if err != nil {
		status, code, msg := codec.MapError(err)
		codec.WriteError(w, status, code, msg)
		return
	}
	codec.WriteJSON(w, 200, map[string]any{"status": "assigned", "incident": incident, "assignment": assignment})
}
func (s *Server) close(w http.ResponseWriter, r *http.Request, id string) {
	if !codec.ReadMethod(w, r, http.MethodPost) {
		return
	}
	var req closeRequest
	if err := codec.DecodeJSON(r, &req); err != nil {
		codec.WriteError(w, 400, "invalid_json", err.Error())
		return
	}
	incident, err := s.coordinator.CloseIncident(id, req.Resolution)
	if err != nil {
		status, code, msg := codec.MapError(err)
		codec.WriteError(w, status, code, msg)
		return
	}
	codec.WriteJSON(w, 200, map[string]any{"status": "closed", "incident": incident})
}

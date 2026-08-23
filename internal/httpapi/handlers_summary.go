package httpapi

import (
	"example.com/habitat-response-coordinator/internal/codec"
	"example.com/habitat-response-coordinator/internal/model"
	"net/http"
)

func (s *Server) summary(w http.ResponseWriter, r *http.Request, id string) {
	if !codec.ReadMethod(w, r, http.MethodGet) {
		return
	}
	payload, err := s.coordinator.Explain(id)
	if err != nil {
		status, code, msg := codec.MapError(err)
		codec.WriteError(w, status, code, msg)
		return
	}
	if assignment, ok := payload["assignment"].(*model.Assignment); ok && assignment != nil {
		payload["assignment"] = map[string]any{"incident_id": assignment.HandoverIncidentID(), "responder_id": assignment.ResponderID}
	}
	codec.WriteJSON(w, 200, payload)
}

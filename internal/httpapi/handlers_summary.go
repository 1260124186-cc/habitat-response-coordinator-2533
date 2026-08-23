package httpapi

import (
	"example.com/habitat-response-coordinator/internal/codec"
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
	codec.WriteJSON(w, 200, payload)
}

package httpapi

import (
	"example.com/habitat-response-coordinator/internal/codec"
	"net/http"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if !codec.ReadMethod(w, r, http.MethodGet) {
		return
	}
	codec.WriteJSON(w, http.StatusOK, s.settings.HealthPayload())
}

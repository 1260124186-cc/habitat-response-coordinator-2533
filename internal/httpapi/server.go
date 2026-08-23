package httpapi

import (
	"example.com/habitat-response-coordinator/internal/config"
	"example.com/habitat-response-coordinator/internal/service"
	"net/http"
	"strings"
)

type Server struct {
	settings    config.Settings
	coordinator *service.Coordinator
	mux         *http.ServeMux
}

func NewServer(settings config.Settings, coordinator *service.Coordinator) http.Handler {
	s := &Server{settings: settings, coordinator: coordinator, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.health)
	s.mux.HandleFunc("/v1/incidents", s.incidents)
	s.mux.HandleFunc("/v1/incidents/open", s.open)
	s.mux.HandleFunc("/v1/incidents/", s.incidentByID)
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Service", s.settings.ServiceName)
	s.mux.ServeHTTP(w, r)
}
func trimPath(path, prefix string) string { return strings.Trim(strings.TrimPrefix(path, prefix), "/") }

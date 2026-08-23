package httpapi

import (
	"net/http"
	"time"
)

type accessLogger struct{ next http.Handler }

func withAccessLog(next http.Handler) http.Handler { return accessLogger{next: next} }
func (m accessLogger) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	w.Header().Set("X-Request-Started", started.UTC().Format(time.RFC3339Nano))
	m.next.ServeHTTP(w, r)
}
func withJSONHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

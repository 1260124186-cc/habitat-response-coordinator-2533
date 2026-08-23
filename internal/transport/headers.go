package transport

import "net/http"

func SetCorrelation(w http.ResponseWriter, id string) { w.Header().Set("X-Correlation-ID", id) }
func SetNoCache(w http.ResponseWriter)                { w.Header().Set("Cache-Control", "no-store") }
func IsJSON(r *http.Request) bool                     { return r.Header.Get("Content-Type") == "application/json" }
func AcceptsJSON(r *http.Request) bool {
	value := r.Header.Get("Accept")
	return value == "" || value == "application/json" || value == "*/*"
}
func MethodName(r *http.Request) string { return r.Method }
func UserAgent(r *http.Request) string  { return r.UserAgent() }

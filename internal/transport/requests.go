package transport

import (
	"net/http"
	"strings"
)

type RequestInfo struct {
	Method      string
	Path        string
	ContentType string
	Accept      string
}

func Inspect(r *http.Request) RequestInfo {
	return RequestInfo{Method: r.Method, Path: r.URL.Path, ContentType: r.Header.Get("Content-Type"), Accept: r.Header.Get("Accept")}
}
func ValidPath(r *http.Request, prefix string) bool { return strings.HasPrefix(r.URL.Path, prefix) }
func HasBody(r *http.Request) bool                  { return r.Body != nil && r.ContentLength != 0 }
func IsWrite(r *http.Request) bool {
	return r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete
}
func QueryValue(r *http.Request, key string) string { return strings.TrimSpace(r.URL.Query().Get(key)) }

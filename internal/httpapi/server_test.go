package httpapi

import (
	"example.com/habitat-response-coordinator/internal/clock"
	"example.com/habitat-response-coordinator/internal/config"
	"example.com/habitat-response-coordinator/internal/service"
	"example.com/habitat-response-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerLifecycle(t *testing.T) {
	repo := store.NewMemoryRepository()
	c := service.NewCoordinator(repo, clock.Fixed{})
	h := NewServer(config.New(":0"), c)
	req := httptest.NewRequest(http.MethodPost, "/v1/incidents", strings.NewReader(`{"id":"http-1","species":"badger","location":"trail","severity":"medium","summary":"needs help"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}

package httpapi

import (
	"encoding/json"
	"example.com/habitat-response-coordinator/internal/clock"
	"example.com/habitat-response-coordinator/internal/config"
	"example.com/habitat-response-coordinator/internal/service"
	"example.com/habitat-response-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func completedIncidentServer(t *testing.T) http.Handler {
	t.Helper()
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := request(http.MethodPost, "/v1/incidents", `{"id":"cycle-http","species":"otter","location":"river bank","severity":"high","summary":"needs field response"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/cycle-http/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("assign=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/cycle-http/close", `{"resolution":"returned to habitat"}`); rec.Code != http.StatusOK {
		t.Fatalf("close=%d %s", rec.Code, rec.Body.String())
	}
	return h
}

func TestIncidentDetailJSONResponseHasNoCycle(t *testing.T) {
	h := completedIncidentServer(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/incidents/cycle-http", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("detail=%d %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("detail body must be valid JSON: %v; body=%q", err, rec.Body.String())
	}
	if payload["incident"] == nil {
		t.Fatalf("detail missing incident: %s", rec.Body.String())
	}
}

func TestIncidentSummaryJSONResponseHasNoCycle(t *testing.T) {
	h := completedIncidentServer(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/incidents/cycle-http/summary", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("summary=%d %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("summary body must be valid JSON: %v; body=%q", err, rec.Body.String())
	}
	if payload["incident"] == nil {
		t.Fatalf("summary missing incident: %s", rec.Body.String())
	}
}

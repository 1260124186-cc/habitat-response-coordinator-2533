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
	"time"
)

func TestDeployedResponderCannotReceiveSecondIncident(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	for _, id := range []string{"first-call", "second-call"} {
		if rec := request(http.MethodPost, "/v1/incidents", `{"id":"`+id+`","species":"otter","location":"river bank","severity":"high","summary":"needs field response"}`); rec.Code != http.StatusCreated {
			t.Fatalf("create %s=%d %s", id, rec.Code, rec.Body.String())
		}
	}
	if rec := request(http.MethodPost, "/v1/incidents/first-call/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("first assignment=%d %s", rec.Code, rec.Body.String())
	}
	rec := request(http.MethodPost, "/v1/incidents/second-call/assign", `{"responder_id":"r-001"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second assignment must reject deployed responder, got=%d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"status":"assigned"`) {
		t.Fatalf("second incident was assigned: %s", rec.Body.String())
	}
}

func TestReleasedResponderCanReceiveLaterIncident(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	for _, id := range []string{"finished-call", "later-call"} {
		if rec := request(http.MethodPost, "/v1/incidents", `{"id":"`+id+`","species":"otter","location":"river bank","severity":"high","summary":"needs field response"}`); rec.Code != http.StatusCreated {
			t.Fatalf("create %s=%d %s", id, rec.Code, rec.Body.String())
		}
	}
	if rec := request(http.MethodPost, "/v1/incidents/finished-call/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("first assignment=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/finished-call/close", `{"resolution":"animal transferred safely"}`); rec.Code != http.StatusOK {
		t.Fatalf("close=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/later-call/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("released responder must be reusable, got=%d %s", rec.Code, rec.Body.String())
	}
}

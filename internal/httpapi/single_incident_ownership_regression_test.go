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

func TestIncidentRejectsSecondResponderOwnership(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := request(http.MethodPost, "/v1/incidents", `{"id":"single-owner","species":"otter","location":"river bank","severity":"high","summary":"requires one field lead"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/single-owner/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("first assignment=%d %s", rec.Code, rec.Body.String())
	}
	rec := request(http.MethodPost, "/v1/incidents/single-owner/assign", `{"responder_id":"r-002"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second responder must be rejected for the same incident, got=%d %s", rec.Code, rec.Body.String())
	}
}

func TestClosedIncidentShowsReleasedAssignment(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := request(http.MethodPost, "/v1/incidents", `{"id":"released-owner","species":"heron","location":"wetland edge","severity":"medium","summary":"needs safe relocation"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/released-owner/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("assignment=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/released-owner/close", `{"resolution":"relocated to protected habitat"}`); rec.Code != http.StatusOK {
		t.Fatalf("close=%d %s", rec.Code, rec.Body.String())
	}
	rec := request(http.MethodGet, "/v1/incidents/released-owner", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail=%d %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Assignment struct {
			Status     string  `json:"status"`
			ReleasedAt *string `json:"released_at"`
		} `json:"assignment"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Assignment.Status != "released" || payload.Assignment.ReleasedAt == nil {
		t.Fatalf("closed incident must retain a released assignment, got=%s released_at=%v body=%s", payload.Assignment.Status, payload.Assignment.ReleasedAt, rec.Body.String())
	}
}

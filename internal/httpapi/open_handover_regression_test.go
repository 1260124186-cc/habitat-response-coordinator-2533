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

type openListPayload struct {
	Incidents []struct {
		ID         string `json:"id"`
		Status     string `json:"status"`
		Resolution string `json:"resolution"`
	} `json:"incidents"`
	Count int `json:"count"`
}

func handoverServer() http.Handler {
	repo := store.NewMemoryRepository()
	coordinator := service.NewCoordinator(repo, clock.Fixed{Value: time.Date(2026, 8, 23, 18, 0, 0, 0, time.UTC)})
	return NewServer(config.New(":0"), coordinator)
}

func handoverRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func createAndCloseForHandover(t *testing.T, h http.Handler, id string) {
	t.Helper()
	if rec := handoverRequest(t, h, http.MethodPost, "/v1/incidents", `{"id":"`+id+`","species":"owl","location":"north marsh","severity":"high","summary":"wing injury"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := handoverRequest(t, h, http.MethodPost, "/v1/incidents/"+id+"/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("assign=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := handoverRequest(t, h, http.MethodPost, "/v1/incidents/"+id+"/close", `{"resolution":"returned to the habitat"}`); rec.Code != http.StatusOK {
		t.Fatalf("close=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestOpenEndpointExcludesClosedIncidentWithResolution(t *testing.T) {
	h := handoverServer()
	createAndCloseForHandover(t, h, "handover-closed")

	rec := handoverRequest(t, h, http.MethodGet, "/v1/incidents/open", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("open=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload openListPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Count != 0 || len(payload.Incidents) != 0 {
		t.Fatalf("closed incident leaked into open handover list: count=%d incidents=%+v", payload.Count, payload.Incidents)
	}
}

func TestOpenEndpointRetainsAssignedIncident(t *testing.T) {
	h := handoverServer()
	if rec := handoverRequest(t, h, http.MethodPost, "/v1/incidents", `{"id":"handover-assigned","species":"badger","location":"ridge","severity":"medium","summary":"needs transport"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := handoverRequest(t, h, http.MethodPost, "/v1/incidents/handover-assigned/assign", `{"responder_id":"r-002"}`); rec.Code != http.StatusOK {
		t.Fatalf("assign=%d body=%s", rec.Code, rec.Body.String())
	}

	rec := handoverRequest(t, h, http.MethodGet, "/v1/incidents/open", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("open=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload openListPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Count != 1 || len(payload.Incidents) != 1 || payload.Incidents[0].ID != "handover-assigned" || payload.Incidents[0].Status != "assigned" {
		t.Fatalf("assigned incident missing from open handover list: count=%d incidents=%+v", payload.Count, payload.Incidents)
	}
}

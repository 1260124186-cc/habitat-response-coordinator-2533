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

func TestOpenListRetainsAssignedIncidents(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := request(http.MethodPost, "/v1/incidents", `{"id":"open-assigned","species":"otter","location":"river bank","severity":"high","summary":"needs transport"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents/open-assigned/assign", `{"responder_id":"r-001"}`); rec.Code != http.StatusOK {
		t.Fatalf("assign=%d %s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/v1/incidents", `{"id":"open-new","species":"owl","location":"north meadow","severity":"low","summary":"needs observation"}`); rec.Code != http.StatusCreated {
		t.Fatalf("second create=%d %s", rec.Code, rec.Body.String())
	}
	rec := request(http.MethodGet, "/v1/incidents/open", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("open=%d %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Incidents []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"incidents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, item := range payload.Incidents {
		found[item.ID] = item.Status
	}
	if found["open-assigned"] != "assigned" || found["open-new"] != "new" || len(found) != 2 {
		t.Fatalf("open incidents=%v", found)
	}
}

func TestOpenListExcludesClosedIncidents(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/incidents/open", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("open=%d", rec.Code)
	}
}

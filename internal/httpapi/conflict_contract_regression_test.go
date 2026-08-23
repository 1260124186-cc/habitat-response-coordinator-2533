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

func TestDuplicateIncidentKeepsConflictContract(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}))
	body := `{"id":"duplicate-http","species":"hawk","location":"ridge","severity":"medium","summary":"needs assessment"}`
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/v1/incidents", strings.NewReader(body)))
	if first.Code != http.StatusCreated {
		t.Fatalf("first=%d %s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/v1/incidents", strings.NewReader(body)))
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate=%d %s", second.Code, second.Body.String())
	}
	var response struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != "conflict" {
		t.Fatalf("error code=%q", response.Code)
	}
}

func TestInvalidIncidentRemainsBadRequest(t *testing.T) {
	h := NewServer(config.New(":0"), service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Now().UTC()}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/incidents", strings.NewReader(`{"id":"","species":"hawk","location":"ridge","severity":"medium","summary":"needs assessment"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}

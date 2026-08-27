package httpapi

import (
    "example.com/habitat-response-coordinator/internal/clock"
    "example.com/habitat-response-coordinator/internal/config"
    "example.com/habitat-response-coordinator/internal/model"
    "example.com/habitat-response-coordinator/internal/service"
    "example.com/habitat-response-coordinator/internal/store"
    "example.com/habitat-response-coordinator/internal/workflow"
    "net/http/httptest"
    "testing"
    "time"
)

func TestSummaryDoesNotContaminateTimelineSlices(t *testing.T) {
    now := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)
    events := []model.TimelineEvent{{ID:"b", IncidentID:"i", Kind:model.TimelineAssigned, At:now}, {ID:"a", IncidentID:"i", Kind:model.TimelineCreated, At:now}}
    _ = workflow.RenderTimeline(events)
    if events[0].ID != "b" { t.Errorf("caller slice reordered: %+v", events) }

    repo := store.NewMemoryRepository()
    c := service.NewCoordinator(repo, clock.Fixed{Value: now})
    if _, err := c.RegisterIncident(model.Incident{ID:"i", Species:"owl", Location:"north", Severity:model.SeverityLow, Summary:"timeline"}); err != nil { t.Fatal(err) }
    storedEvents := []model.TimelineEvent{
        {ID:"b", IncidentID:"i", Kind:model.TimelineAssigned, At:now.Add(2 * time.Minute)},
        {ID:"a", IncidentID:"i", Kind:model.TimelineCreated, At:now.Add(time.Minute)},
    }
    if err := repo.AddTimeline(storedEvents[0]); err != nil { t.Fatal(err) }
    if err := repo.AddTimeline(storedEvents[1]); err != nil { t.Fatal(err) }
    h := NewServer(config.New(":0"), c)
    req := httptest.NewRequest("GET", "/v1/incidents/i", nil); rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
    if rec.Code != 200 { t.Fatalf("code=%d", rec.Code) }
    stored := repo.ListTimeline("i")
    if len(stored) < 3 || stored[1].ID != "b" { t.Errorf("stored timeline contaminated: %+v", stored) }
}

func TestTimelineDetailRegression(t *testing.T) {
    c := service.NewCoordinator(store.NewMemoryRepository(), clock.Fixed{})
    if _, err := c.RegisterIncident(model.Incident{ID:"detail-1", Species:"fox", Location:"ridge", Severity:model.SeverityMedium, Summary:"detail"}); err != nil { t.Fatal(err) }
    if _, err := c.Detail("detail-1"); err != nil { t.Fatal(err) }
}

package service

import (
    "example.com/habitat-response-coordinator/internal/clock"
    "example.com/habitat-response-coordinator/internal/model"
    "example.com/habitat-response-coordinator/internal/store"
    "sync"
    "testing"
    "time"
)

func TestConcurrentRegistrationAudit(t *testing.T) {
    c := NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)})
    const workers = 32
    var wg sync.WaitGroup
    wg.Add(workers)
    for i := 0; i < workers; i++ {
        i := i
        go func() {
            defer wg.Done()
            _, err := c.RegisterIncident(model.Incident{ID: "parallel-" + string(rune('a'+i)), Species: "owl", Location: "north", Severity: model.SeverityMedium, Summary: "parallel intake"})
            if err != nil { t.Errorf("register %d: %v", i, err) }
        }()
    }
    wg.Wait()
    if got := c.metrics.Get("incidents_created"); got != workers { t.Fatalf("created=%d", got) }
}

func TestLifecycleRegression(t *testing.T) {
    c := testCoordinator()
    if _, err := c.RegisterIncident(model.Incident{ID: "reg-1", Species: "fox", Location: "ridge", Severity: model.SeverityHigh, Summary: "caught"}); err != nil { t.Fatal(err) }
    if _, _, err := c.AssignIncident("reg-1", "r-001"); err != nil { t.Fatal(err) }
    if _, err := c.CloseIncident("reg-1", "released"); err != nil { t.Fatal(err) }
}

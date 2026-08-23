package service

import (
	"example.com/habitat-response-coordinator/internal/clock"
	"example.com/habitat-response-coordinator/internal/model"
	"example.com/habitat-response-coordinator/internal/store"
	"testing"
	"time"
)

func testCoordinator() *Coordinator {
	return NewCoordinator(store.NewMemoryRepository(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)})
}
func TestLifecycle(t *testing.T) {
	c := testCoordinator()
	incident, err := c.RegisterIncident(model.Incident{ID: "i-1", Species: "fox", Location: "ridge", Severity: model.SeverityHigh, Summary: "caught in fence"})
	if err != nil {
		t.Fatal(err)
	}
	if incident.Status != model.StatusNew {
		t.Fatalf("status=%s", incident.Status)
	}
	assigned, a, err := c.AssignIncident("i-1", "r-001")
	if err != nil {
		t.Fatal(err)
	}
	if assigned.Status != model.StatusAssigned || a.ResponderID != "r-001" {
		t.Fatalf("assignment=%+v", assigned)
	}
	closed, err := c.CloseIncident("i-1", "released safely")
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != model.StatusClosed {
		t.Fatalf("status=%s", closed.Status)
	}
	detail, err := c.Detail("i-1")
	if err != nil || len(detail.Timeline) != 3 {
		t.Fatalf("detail=%+v err=%v", detail, err)
	}
}
func TestRejectsUnavailableResponder(t *testing.T) {
	c := testCoordinator()
	_, err := c.RegisterIncident(model.Incident{ID: "i-2", Species: "owl", Location: "marsh edge", Severity: model.SeverityLow, Summary: "needs assessment"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.AssignIncident("i-2", "missing")
	if err == nil {
		t.Fatal("expected missing responder")
	}
}

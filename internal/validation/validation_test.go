package validation

import (
	"example.com/habitat-response-coordinator/internal/model"
	"testing"
)

func TestIncidentInput(t *testing.T) {
	base := model.Incident{ID: "ok", Species: "owl", Location: "north", Severity: model.SeverityMedium, Summary: "injury"}
	if err := IncidentInput(base); err != nil {
		t.Fatal(err)
	}
	base.Severity = "unknown"
	if err := IncidentInput(base); err == nil {
		t.Fatal("expected severity error")
	}
}
func TestResolution(t *testing.T) {
	if err := Resolution("   "); err == nil {
		t.Fatal("expected empty resolution error")
	}
}

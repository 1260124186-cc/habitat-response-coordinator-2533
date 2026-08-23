package store

import (
	"example.com/habitat-response-coordinator/internal/model"
	"testing"
	"time"
)

func TestRepositoryOpenListExcludesClosedResolvedIncident(t *testing.T) {
	repo := NewMemoryRepository()
	now := time.Date(2026, 8, 23, 18, 30, 0, 0, time.UTC)
	closed := model.Incident{
		ID:         "stored-closed",
		Species:    "owl",
		Location:   "north marsh",
		Severity:   model.SeverityHigh,
		Summary:    "wing injury",
		Status:     model.StatusClosed,
		Resolution: "returned to the habitat",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := repo.CreateIncident(closed); err != nil {
		t.Fatal(err)
	}
	if got := repo.ListIncidents(true); len(got) != 0 {
		t.Fatalf("closed resolved incident leaked from repository open list: %+v", got)
	}
}

func TestRepositoryOpenListKeepsAssignedIncident(t *testing.T) {
	repo := NewMemoryRepository()
	now := time.Date(2026, 8, 23, 18, 31, 0, 0, time.UTC)
	assigned := model.Incident{
		ID:           "stored-assigned",
		Species:      "badger",
		Location:     "ridge",
		Severity:     model.SeverityMedium,
		Summary:      "needs transport",
		Status:       model.StatusAssigned,
		AssignmentID: "asg-stored-assigned",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := repo.CreateIncident(assigned); err != nil {
		t.Fatal(err)
	}
	got := repo.ListIncidents(true)
	if len(got) != 1 || got[0].ID != assigned.ID || got[0].Status != model.StatusAssigned {
		t.Fatalf("assigned incident missing from repository open list: %+v", got)
	}
}

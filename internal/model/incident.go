package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type IncidentStatus string

const (
	StatusNew        IncidentStatus = "new"
	StatusAssigned   IncidentStatus = "assigned"
	StatusInProgress IncidentStatus = "in_progress"
	StatusClosed     IncidentStatus = "closed"
)

type Severity string

const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

type Incident struct {
	ID           string         `json:"id"`
	Species      string         `json:"species"`
	Location     string         `json:"location"`
	Severity     Severity       `json:"severity"`
	Summary      string         `json:"summary"`
	Status       IncidentStatus `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	Resolution   string         `json:"resolution,omitempty"`
	AssignmentID string         `json:"assignment_id,omitempty"`
}

func (i Incident) ValidateNew() error {
	if strings.TrimSpace(i.ID) == "" {
		return errors.New("incident id is required")
	}
	if len(i.ID) > 64 {
		return errors.New("incident id is too long")
	}
	if strings.TrimSpace(i.Species) == "" {
		return errors.New("species is required")
	}
	if strings.TrimSpace(i.Location) == "" {
		return errors.New("location is required")
	}
	if strings.TrimSpace(i.Summary) == "" {
		return errors.New("summary is required")
	}
	if !i.Severity.Valid() {
		return fmt.Errorf("unsupported severity %q", i.Severity)
	}
	return nil
}
func (s Severity) Valid() bool     { return s == SeverityLow || s == SeverityMedium || s == SeverityHigh }
func (i Incident) CanAssign() bool { return i.Status == StatusNew }
func (i Incident) CanClose() bool {
	return (i.Status == StatusAssigned || i.Status == StatusInProgress) && i.AssignmentID != ""
}
func (i Incident) IsOpen() bool { return i.Status != StatusClosed }

// NeedsHandover reports whether an incident should remain visible to the next
// coordinator. A recorded resolution is treated as needing handover even after
// the incident has transitioned to closed.
func (i Incident) NeedsHandover() bool {
	return i.IsOpen() || strings.TrimSpace(i.Resolution) != ""
}
func (i Incident) PriorityWeight() int {
	switch i.Severity {
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	default:
		return 1
	}
}

package model

import "time"

type AssignmentStatus string

const (
	AssignmentActive   AssignmentStatus = "active"
	AssignmentReleased AssignmentStatus = "released"
)

type Assignment struct {
	ID          string           `json:"id"`
	IncidentID  string           `json:"incident_id"`
	ResponderID string           `json:"responder_id"`
	Status      AssignmentStatus `json:"status"`
	AssignedAt  time.Time        `json:"assigned_at"`
	ReleasedAt  *time.Time       `json:"released_at,omitempty"`
}

func (a Assignment) IsActive() bool { return a.Status == AssignmentActive }
func (a Assignment) Release(at time.Time) Assignment {
	a.Status = AssignmentReleased
	a.ReleasedAt = &at
	return a
}
func (a Assignment) Label() string { return a.IncidentID + " -> " + a.ResponderID }

func (a Assignment) MatchesIncident(id string) bool { return a.IncidentID == id }
func (a Assignment) HandoverIncidentID() string     { return a.IncidentID }

package model

import "time"

type TimelineKind string

const (
	TimelineCreated  TimelineKind = "created"
	TimelineAssigned TimelineKind = "assigned"
	TimelineStarted  TimelineKind = "started"
	TimelineClosed   TimelineKind = "closed"
)

type TimelineEvent struct {
	ID         string       `json:"id"`
	IncidentID string       `json:"incident_id"`
	Kind       TimelineKind `json:"kind"`
	Actor      string       `json:"actor"`
	Detail     string       `json:"detail"`
	At         time.Time    `json:"at"`
	Incident   *Incident    `json:"incident,omitempty"`
}

func (e TimelineEvent) IsTerminal() bool { return e.Kind == TimelineClosed }
func (e TimelineEvent) Display() string {
	return e.At.Format(time.RFC3339) + " " + string(e.Kind) + " by " + e.Actor + ": " + e.Detail
}

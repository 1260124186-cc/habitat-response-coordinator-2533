package store

import (
	"example.com/habitat-response-coordinator/internal/model"
)

type Repository interface {
	CreateIncident(model.Incident) error
	GetIncident(string) (model.Incident, error)
	UpdateIncident(model.Incident) error
	ListIncidents(bool) []model.Incident
	GetResponder(string) (model.Responder, error)
	UpdateResponder(model.Responder) error
	ListResponders() []model.Responder
	CreateAssignment(model.Assignment) error
	GetAssignment(string) (model.Assignment, error)
	GetActiveAssignmentForIncident(string) (model.Assignment, error)
	ListAssignmentsForIncident(string) []model.Assignment
	AddTimeline(model.TimelineEvent) error
	ListTimeline(string) []model.TimelineEvent
}

package policy

import "example.com/habitat-response-coordinator/internal/model"

type Transition struct {
	From  model.IncidentStatus
	To    model.IncidentStatus
	Actor string
}

func AllowedTransitions() []Transition {
	return []Transition{{model.StatusNew, model.StatusAssigned, "coordinator"}, {model.StatusAssigned, model.StatusInProgress, "responder"}, {model.StatusAssigned, model.StatusClosed, "responder"}, {model.StatusInProgress, model.StatusClosed, "responder"}}
}
func CanTransition(from, to model.IncidentStatus) bool {
	for _, rule := range AllowedTransitions() {
		if rule.From == from && rule.To == to {
			return true
		}
	}
	return false
}
func IsTerminal(status model.IncidentStatus) bool { return status == model.StatusClosed }
func IsKnown(status model.IncidentStatus) bool {
	switch status {
	case model.StatusNew, model.StatusAssigned, model.StatusInProgress, model.StatusClosed:
		return true
	default:
		return false
	}
}
func TransitionName(from, to model.IncidentStatus) string {
	for _, rule := range AllowedTransitions() {
		if rule.From == from && rule.To == to {
			return rule.Actor
		}
	}
	return "forbidden"
}

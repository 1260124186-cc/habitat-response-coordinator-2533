package validation

import "example.com/habitat-response-coordinator/internal/model"

func Assignable(incident model.Incident) error {
	if !incident.CanAssign() {
		return model.ErrInvalidState
	}
	return nil
}
func Closable(incident model.Incident) error {
	if !incident.CanClose() {
		return model.ErrInvalidState
	}
	return nil
}
func OpenStatus(status model.IncidentStatus) bool {
	return status == model.StatusNew || status == model.StatusAssigned || status == model.StatusInProgress
}

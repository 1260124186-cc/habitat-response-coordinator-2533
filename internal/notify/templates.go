package notify

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
)

func CreatedMessage(i model.Incident) Message {
	return Message{Topic: "incident.created", IncidentID: i.ID, Body: fmt.Sprintf("new %s incident at %s", i.Species, i.Location), At: i.CreatedAt}
}
func AssignedMessage(i model.Incident, responder string) Message {
	return Message{Topic: "incident.assigned", IncidentID: i.ID, Body: fmt.Sprintf("%s assigned to %s", i.ID, responder), At: i.UpdatedAt}
}
func ClosedMessage(i model.Incident) Message {
	return Message{Topic: "incident.closed", IncidentID: i.ID, Body: fmt.Sprintf("resolution: %s", i.Resolution), At: i.UpdatedAt}
}

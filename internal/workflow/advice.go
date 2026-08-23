package workflow

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
)

func NextStep(incident model.Incident) string {
	switch incident.Status {
	case model.StatusNew:
		return "assign a responder"
	case model.StatusAssigned:
		return "begin field work"
	case model.StatusInProgress:
		return "record resolution"
	case model.StatusClosed:
		return "archive after handover"
	default:
		return "review status"
	}
}
func PriorityLabel(incident model.Incident) string {
	switch incident.PriorityWeight() {
	case 3:
		return "urgent"
	case 2:
		return "normal"
	default:
		return "routine"
	}
}
func SummaryLine(incident model.Incident) string {
	return fmt.Sprintf("%s [%s] at %s: %s", incident.ID, PriorityLabel(incident), incident.Location, incident.Summary)
}

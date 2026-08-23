package incidentview

import (
	"example.com/habitat-response-coordinator/internal/model"
	"example.com/habitat-response-coordinator/internal/workflow"
	"fmt"
	"strings"
)

type View struct {
	ID       string               `json:"id"`
	Headline string               `json:"headline"`
	Status   model.IncidentStatus `json:"status"`
	Priority string               `json:"priority"`
	Next     string               `json:"next"`
	Timeline []string             `json:"timeline"`
}

func Build(i model.Incident, events []model.TimelineEvent) View {
	timeline := workflow.RenderTimeline(events)
	return View{ID: i.ID, Headline: headline(i), Status: i.Status, Priority: workflow.PriorityLabel(i), Next: workflow.NextStep(i), Timeline: timeline}
}
func headline(i model.Incident) string { return fmt.Sprintf("%s at %s", i.Species, i.Location) }
func Compact(v View) string {
	return strings.Join([]string{v.ID, v.Headline, string(v.Status), v.Priority, v.Next}, " | ")
}
func HasClosed(v View) bool    { return v.Status == model.StatusClosed }
func TimelineCount(v View) int { return len(v.Timeline) }
func PriorityRank(v View) int {
	switch v.Priority {
	case "urgent":
		return 3
	case "normal":
		return 2
	default:
		return 1
	}
}
func Compare(a, b View) bool {
	if PriorityRank(a) != PriorityRank(b) {
		return PriorityRank(a) > PriorityRank(b)
	}
	return a.ID < b.ID
}

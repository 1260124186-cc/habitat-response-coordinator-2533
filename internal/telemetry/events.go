package telemetry

import (
	"example.com/habitat-response-coordinator/internal/model"
	"strings"
	"time"
)

type Event struct {
	Kind     string
	Resource string
	Status   string
	At       time.Time
}

func IncidentEvent(kind string, i model.Incident, at time.Time) Event {
	return Event{Kind: kind, Resource: i.ID, Status: string(i.Status), At: at}
}
func EventKey(e Event) string { return strings.Join([]string{e.Kind, e.Resource, e.Status}, "/") }
func IsTerminal(e Event) bool { return e.Status == string(model.StatusClosed) }
func Summarize(events []Event) map[string]int {
	out := map[string]int{}
	for _, e := range events {
		out[e.Kind]++
	}
	return out
}
func Latest(events []Event) Event {
	if len(events) == 0 {
		return Event{}
	}
	return events[len(events)-1]
}
func FilterResource(events []Event, id string) []Event {
	out := []Event{}
	for _, e := range events {
		if e.Resource == id {
			out = append(out, e)
		}
	}
	return out
}

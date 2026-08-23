package workflow

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"strings"
)

func SequencedTimeline(events []model.TimelineEvent) []model.TimelineEvent {
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].ID < events[j].ID
		}
		return events[i].At.Before(events[j].At)
	})
	return events
}
func RenderTimeline(events []model.TimelineEvent) []string {
	sequenced := SequencedTimeline(events)
	lines := make([]string, 0, len(sequenced))
	for _, event := range sequenced {
		lines = append(lines, event.Display())
	}
	return lines
}
func LastKind(events []model.TimelineEvent) model.TimelineKind {
	sequenced := SequencedTimeline(events)
	if len(sequenced) == 0 {
		return ""
	}
	return sequenced[len(sequenced)-1].Kind
}
func JoinDetails(events []model.TimelineEvent) string {
	return strings.Join(RenderTimeline(events), "\n")
}

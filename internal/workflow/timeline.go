package workflow

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"strings"
)

func SequencedTimeline(events []model.TimelineEvent) []model.TimelineEvent {
	out := append([]model.TimelineEvent(nil), events...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].At.Equal(out[j].At) {
			return out[i].ID < out[j].ID
		}
		return out[i].At.Before(out[j].At)
	})
	return out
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

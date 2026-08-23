package workflow

import (
    "example.com/habitat-response-coordinator/internal/model"
    "testing"
    "time"
)

func TestRenderTimelineDoesNotMutateCallerSlice(t *testing.T) {
    now := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)
    events := []model.TimelineEvent{{ID:"b", IncidentID:"i", Kind:model.TimelineAssigned, At:now}, {ID:"a", IncidentID:"i", Kind:model.TimelineCreated, At:now}}
    _ = RenderTimeline(events)
    if events[0].ID != "b" { t.Fatalf("caller slice reordered: %+v", events) }
}

func TestTimelineSortRegression(t *testing.T) {
    now := time.Now(); events := []model.TimelineEvent{{ID:"late", At:now.Add(time.Minute)}, {ID:"early", At:now}}
    out := SequencedTimeline(events)
    if out[0].ID != "early" { t.Fatalf("out=%v", out) }
}

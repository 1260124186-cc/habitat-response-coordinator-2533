package workflow

import (
	"example.com/habitat-response-coordinator/internal/model"
	"testing"
	"time"
)

func TestSequencedTimeline(t *testing.T) {
	now := time.Now()
	events := []model.TimelineEvent{{ID: "b", At: now}, {ID: "a", At: now}}
	out := SequencedTimeline(events)
	if out[0].ID != "a" {
		t.Fatalf("sequence=%v", out)
	}
}

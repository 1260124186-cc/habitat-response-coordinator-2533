package store

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
	"sort"
	"strings"
	"time"
)

type RepositoryHealth struct {
	IncidentCount         int       `json:"incident_count"`
	ResponderCount        int       `json:"responder_count"`
	ActiveAssignmentCount int       `json:"active_assignment_count"`
	TimelineCount         int       `json:"timeline_count"`
	CheckedAt             time.Time `json:"checked_at"`
	Ready                 bool      `json:"ready"`
}

func Health(repo Repository, now time.Time) RepositoryHealth {
	incidents := repo.ListIncidents(false)
	responders := repo.ListResponders()
	active := 0
	timeline := 0
	for _, incident := range incidents {
		active += len(repo.ListAssignmentsForIncident(incident.ID))
		timeline += len(repo.ListTimeline(incident.ID))
	}
	return RepositoryHealth{IncidentCount: len(incidents), ResponderCount: len(responders), ActiveAssignmentCount: active, TimelineCount: timeline, CheckedAt: now, Ready: len(responders) > 0}
}
func DescribeHealth(status RepositoryHealth) string {
	return fmt.Sprintf("incidents=%d responders=%d assignments=%d timeline=%d ready=%t", status.IncidentCount, status.ResponderCount, status.ActiveAssignmentCount, status.TimelineCount, status.Ready)
}
func ResponderIDs(repo Repository) []string {
	items := repo.ListResponders()
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	sort.Strings(out)
	return out
}
func OpenLocations(repo Repository) []string {
	seen := map[string]bool{}
	for _, item := range repo.ListIncidents(true) {
		seen[item.Location] = true
	}
	out := make([]string, 0, len(seen))
	for location := range seen {
		out = append(out, location)
	}
	sort.Strings(out)
	return out
}
func IncidentMatches(repo Repository, id string, predicate func(model.Incident) bool) bool {
	item, err := repo.GetIncident(id)
	return err == nil && predicate(item)
}
func HasSpecies(repo Repository, species string) bool {
	needle := strings.ToLower(strings.TrimSpace(species))
	return len(FilterBySpecies(repo, needle)) > 0
}
func IsReady(repo Repository) bool { return Health(repo, time.Now().UTC()).Ready }
func OpenIncidentIDs(repo Repository) []string {
	items := repo.ListIncidents(true)
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}
func ClosedIncidentIDs(repo Repository) []string {
	items := repo.ListIncidents(false)
	out := make([]string, 0)
	for _, item := range items {
		if item.Status == model.StatusClosed {
			out = append(out, item.ID)
		}
	}
	return out
}
func CountSeverity(repo Repository, severity model.Severity) int {
	return len(FilterBySeverity(repo, severity))
}
func CountStatus(repo Repository, status model.IncidentStatus) int {
	count := 0
	for _, item := range repo.ListIncidents(false) {
		if item.Status == status {
			count++
		}
	}
	return count
}
func HasAssignment(repo Repository, id string) bool {
	return len(repo.ListAssignmentsForIncident(id)) > 0
}
func HasTimeline(repo Repository, id string) bool { return len(repo.ListTimeline(id)) > 0 }
func ResponderStatusCount(repo Repository, status model.ResponderStatus) int {
	count := 0
	for _, item := range repo.ListResponders() {
		if item.Status == status {
			count++
		}
	}
	return count
}

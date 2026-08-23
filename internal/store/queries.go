package store

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"strings"
)

func FilterBySpecies(repo Repository, species string) []model.Incident {
	items := repo.ListIncidents(false)
	needle := strings.ToLower(strings.TrimSpace(species))
	out := []model.Incident{}
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Species), needle) {
			out = append(out, item)
		}
	}
	return out
}
func FilterBySeverity(repo Repository, severity model.Severity) []model.Incident {
	items := repo.ListIncidents(false)
	out := []model.Incident{}
	for _, item := range items {
		if item.Severity == severity {
			out = append(out, item)
		}
	}
	return out
}
func SortByPriority(items []model.Incident) []model.Incident {
	out := append([]model.Incident(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].PriorityWeight() == out[j].PriorityWeight() {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].PriorityWeight() > out[j].PriorityWeight()
	})
	return out
}
func StatusCounts(repo Repository) map[model.IncidentStatus]int {
	out := map[model.IncidentStatus]int{}
	for _, item := range repo.ListIncidents(false) {
		out[item.Status]++
	}
	return out
}
func ActiveResponderCount(repo Repository) int {
	count := 0
	for _, item := range repo.ListResponders() {
		if item.Status == model.ResponderAvailable || item.Status == model.ResponderDeployed {
			count++
		}
	}
	return count
}
func TimelineText(repo Repository, id string) []string {
	events := repo.ListTimeline(id)
	out := make([]string, 0, len(events))
	for _, event := range events {
		out = append(out, event.Display())
	}
	return out
}

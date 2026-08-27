package query

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
)

type SortMode string

const (
	SortByCreated  SortMode = "created"
	SortByPriority SortMode = "priority"
	SortByLocation SortMode = "location"
)

func Sort(items []model.Incident, mode SortMode) []model.Incident {
	out := append([]model.Incident(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		switch mode {
		case SortByPriority:
			return out[i].PriorityWeight() > out[j].PriorityWeight()
		case SortByLocation:
			return out[i].Location < out[j].Location
		default:
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
	})
	return out
}
func GroupByStatus(items []model.Incident) map[model.IncidentStatus][]model.Incident {
	groups := map[model.IncidentStatus][]model.Incident{}
	for _, item := range items {
		groups[item.Status] = append(groups[item.Status], item)
	}
	return groups
}
func CountBySeverity(items []model.Incident) map[model.Severity]int {
	out := map[model.Severity]int{}
	for _, item := range items {
		out[item.Severity]++
	}
	return out
}

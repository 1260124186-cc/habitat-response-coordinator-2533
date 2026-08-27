package service

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"strings"
)

type SummaryStats struct {
	Open         int      `json:"open"`
	Closed       int      `json:"closed"`
	HighPriority int      `json:"high_priority"`
	Locations    []string `json:"locations"`
}

func (c *Coordinator) Stats() SummaryStats {
	items := c.repo.ListIncidents(false)
	stats := SummaryStats{}
	locations := map[string]bool{}
	for _, item := range items {
		if item.Status == model.StatusClosed {
			stats.Closed++
		} else {
			stats.Open++
		}
		if item.Severity == model.SeverityHigh && item.Status != model.StatusClosed {
			stats.HighPriority++
		}
		locations[item.Location] = true
	}
	for location := range locations {
		stats.Locations = append(stats.Locations, location)
	}
	sort.Strings(stats.Locations)
	return stats
}
func (c *Coordinator) OpenByLocation(fragment string) []model.Incident {
	fragment = strings.ToLower(strings.TrimSpace(fragment))
	out := []model.Incident{}
	for _, item := range c.repo.ListIncidents(true) {
		if strings.Contains(strings.ToLower(item.Location), fragment) {
			out = append(out, item)
		}
	}
	return out
}
func (c *Coordinator) HasOpenHighPriority() bool {
	for _, item := range c.repo.ListIncidents(true) {
		if item.Severity == model.SeverityHigh {
			return true
		}
	}
	return false
}
func (c *Coordinator) TimelineCount(id string) int { return len(c.repo.ListTimeline(id)) }
func (c *Coordinator) AssignmentCount(id string) int {
	return len(c.repo.ListAssignmentsForIncident(id))
}
func (c *Coordinator) StatusName(id string) (string, error) {
	item, err := c.repo.GetIncident(id)
	if err != nil {
		return "", err
	}
	return string(item.Status), nil
}
func (c *Coordinator) PriorityName(id string) (string, error) {
	item, err := c.repo.GetIncident(id)
	if err != nil {
		return "", err
	}
	return item.SeverityDescription(), nil
}

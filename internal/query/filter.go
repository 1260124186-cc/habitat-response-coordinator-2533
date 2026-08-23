package query

import (
	"example.com/habitat-response-coordinator/internal/model"
	"strings"
)

type Filter struct {
	Species  string
	Location string
	Severity model.Severity
	Status   model.IncidentStatus
}

func (f Filter) Match(v model.Incident) bool {
	if f.Species != "" && !strings.Contains(strings.ToLower(v.Species), strings.ToLower(f.Species)) {
		return false
	}
	if f.Location != "" && !strings.Contains(strings.ToLower(v.Location), strings.ToLower(f.Location)) {
		return false
	}
	if f.Severity != "" && v.Severity != f.Severity {
		return false
	}
	if f.Status != "" && v.Status != f.Status {
		return false
	}
	return true
}
func Apply(items []model.Incident, f Filter) []model.Incident {
	out := make([]model.Incident, 0)
	for _, item := range items {
		if f.Match(item) {
			out = append(out, item)
		}
	}
	return out
}
func OpenOnly(items []model.Incident) []model.Incident {
	return Apply(items, Filter{Status: model.StatusNew})
}
func BySpecies(items []model.Incident, species string) []model.Incident {
	return Apply(items, Filter{Species: species})
}

// HandoverOpen keeps incidents that the handover view considers actionable.
func HandoverOpen(items []model.Incident) []model.Incident {
	out := make([]model.Incident, 0, len(items))
	for _, item := range items {
		if item.NeedsHandover() || strings.TrimSpace(item.Resolution) != "" {
			out = append(out, item)
		}
	}
	return out
}

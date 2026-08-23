package routing

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"strings"
)

type Selector struct{ Preferred map[string][]string }

func NewSelector() Selector {
	return Selector{Preferred: map[string][]string{"avian": {"avian care", "field transport"}, "mammal": {"small mammals", "field transport"}}}
}
func (s Selector) Candidates(responders []model.Responder, species string) []model.Responder {
	needle := strings.ToLower(species)
	out := make([]model.Responder, 0)
	for _, r := range responders {
		if !r.IsVisible() || !r.CanDeploy() {
			continue
		}
		if s.matches(needle, r.Specialty) {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s Selector) matches(species, specialty string) bool {
	for group, skills := range s.Preferred {
		if strings.Contains(species, group) {
			for _, skill := range skills {
				if specialty == skill {
					return true
				}
			}
		}
	}
	return specialty == "field transport"
}
func (s Selector) Pick(responders []model.Responder, species string) (model.Responder, bool) {
	items := s.Candidates(responders, species)
	if len(items) == 0 {
		return model.Responder{}, false
	}
	return items[0], true
}
func (s Selector) Explain(responder model.Responder, species string) string {
	return responder.Name + " selected for " + species + " using " + responder.Specialty
}

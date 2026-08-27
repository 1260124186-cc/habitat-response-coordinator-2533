package policy

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
)

type SeverityPolicy struct {
	Escalation         map[model.Severity]string
	MaxResponseMinutes map[model.Severity]int
}

func DefaultSeverityPolicy() SeverityPolicy {
	return SeverityPolicy{Escalation: map[model.Severity]string{model.SeverityLow: "routine", model.SeverityMedium: "standard", model.SeverityHigh: "urgent"}, MaxResponseMinutes: map[model.Severity]int{model.SeverityLow: 120, model.SeverityMedium: 45, model.SeverityHigh: 15}}
}
func (p SeverityPolicy) Label(s model.Severity) string {
	if label, ok := p.Escalation[s]; ok {
		return label
	}
	return "unknown"
}
func (p SeverityPolicy) Deadline(s model.Severity) int {
	if minutes, ok := p.MaxResponseMinutes[s]; ok {
		return minutes
	}
	return 0
}
func (p SeverityPolicy) Describe(i model.Incident) string {
	return fmt.Sprintf("%s response within %d minutes", p.Label(i.Severity), p.Deadline(i.Severity))
}
func (p SeverityPolicy) RequiresSupervisor(s model.Severity) bool { return s == model.SeverityHigh }
func (p SeverityPolicy) Validate() error {
	for _, s := range []model.Severity{model.SeverityLow, model.SeverityMedium, model.SeverityHigh} {
		if p.Deadline(s) <= 0 {
			return fmt.Errorf("missing deadline for %s", s)
		}
	}
	return nil
}

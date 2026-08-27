package model

import "strings"

func NormalizeSpecies(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func NormalizeLocation(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
func NormalizeSummary(value string) string { return strings.TrimSpace(value) }
func StatusDescription(status IncidentStatus) string {
	switch status {
	case StatusNew:
		return "awaiting assignment"
	case StatusAssigned:
		return "responder assigned"
	case StatusInProgress:
		return "field work in progress"
	case StatusClosed:
		return "closed and ready for handover"
	default:
		return "unknown status"
	}
}
func SeverityDescription(severity Severity) string {
	switch severity {
	case SeverityHigh:
		return "urgent response"
	case SeverityMedium:
		return "standard response"
	case SeverityLow:
		return "routine response"
	default:
		return "unclassified"
	}
}
func ResponderDescription(status ResponderStatus) string {
	switch status {
	case ResponderAvailable:
		return "available for a new incident"
	case ResponderDeployed:
		return "currently deployed"
	case ResponderOffline:
		return "offline"
	default:
		return "unknown availability"
	}
}
func AssignmentDescription(status AssignmentStatus) string {
	if status == AssignmentActive {
		return "active field assignment"
	}
	return "released field assignment"
}
func TimelineDescription(kind TimelineKind) string {
	switch kind {
	case TimelineCreated:
		return "incident registered"
	case TimelineAssigned:
		return "responder assigned"
	case TimelineStarted:
		return "field work started"
	case TimelineClosed:
		return "incident closed"
	default:
		return "timeline update"
	}
}
func IsUrgent(severity Severity) bool { return severity == SeverityHigh }

func (i Incident) SeverityDescription() string { return SeverityDescription(i.Severity) }

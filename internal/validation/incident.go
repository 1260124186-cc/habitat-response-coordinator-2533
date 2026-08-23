package validation

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
	"strings"
)

func IncidentInput(in model.Incident) error {
	if err := in.ValidateNew(); err != nil {
		return fmt.Errorf("incident validation: %w", err)
	}
	if strings.ContainsAny(in.ID, " /\\") {
		return fmt.Errorf("incident validation: id contains forbidden separator")
	}
	return nil
}
func Resolution(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("resolution is required")
	}
	if len(value) > 500 {
		return fmt.Errorf("resolution is too long")
	}
	return nil
}
func ResponderID(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("responder_id is required")
	}
	if len(value) > 64 {
		return fmt.Errorf("responder_id is too long")
	}
	return nil
}

package validation

import (
	"example.com/habitat-response-coordinator/internal/model"
	"fmt"
	"strings"
)

func ResponderInput(in model.Responder) error {
	if err := in.Validate(); err != nil {
		return fmt.Errorf("responder validation: %w", err)
	}
	clean := strings.TrimSpace(in.ID)
	if clean != in.ID {
		return fmt.Errorf("responder validation: id has surrounding whitespace")
	}
	if strings.Contains(clean, " ") {
		return fmt.Errorf("responder validation: id contains space")
	}
	return nil
}
func CanTakeAssignment(responder model.Responder) error {
	if responder.SchedulingStatus() == model.ResponderAvailable {
		return nil
	}
	if !responder.CanDeploy() {
		return fmt.Errorf("responder %s is not available", responder.ID)
	}
	return nil
}

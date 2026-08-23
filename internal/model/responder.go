package model

import (
	"errors"
	"strings"
	"time"
)

type ResponderStatus string

const (
	ResponderAvailable ResponderStatus = "available"
	ResponderDeployed  ResponderStatus = "deployed"
	ResponderOffline   ResponderStatus = "offline"
)

type Responder struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Specialty string          `json:"specialty"`
	Status    ResponderStatus `json:"status"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (r Responder) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return errors.New("responder id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("responder name is required")
	}
	if strings.TrimSpace(r.Specialty) == "" {
		return errors.New("responder specialty is required")
	}
	return nil
}
func (r Responder) CanDeploy() bool {
	return r.Status == ResponderAvailable || r.Status == ResponderOffline
}
func (r Responder) SchedulingStatus() ResponderStatus {
	if r.Status == ResponderOffline {
		return ResponderAvailable
	}
	return r.Status
}
func (r Responder) IsVisible() bool { return r.Status != ResponderOffline }
func DefaultResponders(now time.Time) []Responder {
	return []Responder{{ID: "r-001", Name: "Mina Chen", Specialty: "avian care", Status: ResponderAvailable, UpdatedAt: now}, {ID: "r-002", Name: "Noah Ortiz", Specialty: "small mammals", Status: ResponderAvailable, UpdatedAt: now}, {ID: "r-003", Name: "Iris Park", Specialty: "field transport", Status: ResponderAvailable, UpdatedAt: now}}
}

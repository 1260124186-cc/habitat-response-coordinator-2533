package store

import (
	"encoding/json"
	"example.com/habitat-response-coordinator/internal/model"
)

type Snapshot struct {
	Incidents   []model.Incident   `json:"incidents"`
	Responders  []model.Responder  `json:"responders"`
	Assignments []model.Assignment `json:"assignments"`
}

func Export(repo Repository) Snapshot {
	return Snapshot{Incidents: repo.ListIncidents(false), Responders: repo.ListResponders()}
}
func EncodeSnapshot(repo Repository) ([]byte, error) {
	return json.MarshalIndent(Export(repo), "", "  ")
}

package health

import (
	"example.com/habitat-response-coordinator/internal/store"
	"fmt"
	"time"
)

type Status struct {
	Name      string    `json:"name"`
	Ready     bool      `json:"ready"`
	CheckedAt time.Time `json:"checked_at"`
	Detail    string    `json:"detail"`
}

func CheckRepository(repo store.Repository, now time.Time) Status {
	responders := len(repo.ListResponders())
	return Status{Name: "repository", Ready: responders > 0, CheckedAt: now, Detail: fmt.Sprintf("%d responders loaded", responders)}
}
func Overall(statuses []Status) bool {
	for _, status := range statuses {
		if !status.Ready {
			return false
		}
	}
	return true
}
func Describe(status Status) string {
	if status.Ready {
		return status.Name + " ready: " + status.Detail
	}
	return status.Name + " not ready: " + status.Detail
}

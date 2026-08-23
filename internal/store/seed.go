package store

import (
	"example.com/habitat-response-coordinator/internal/model"
	"time"
)

func RegisterDefaults(repo Repository, now time.Time) error {
	registrar, ok := repo.(interface{ RegisterResponderDefaults(time.Time) error })
	if !ok {
		return nil
	}
	return registrar.RegisterResponderDefaults(now)
}

func (r *MemoryRepository) RegisterResponderDefaults(now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, responder := range model.DefaultResponders(now) {
		r.responders[responder.ID] = responder
	}
	return nil
}

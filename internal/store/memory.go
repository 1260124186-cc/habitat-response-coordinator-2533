package store

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu          sync.RWMutex
	incidents   map[string]model.Incident
	responders  map[string]model.Responder
	assignments map[string]model.Assignment
	timeline    map[string][]model.TimelineEvent
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{incidents: map[string]model.Incident{}, responders: map[string]model.Responder{}, assignments: map[string]model.Assignment{}, timeline: map[string][]model.TimelineEvent{}}
}
func (r *MemoryRepository) CreateIncident(v model.Incident) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.incidents[v.ID]; ok {
		return model.ErrConflict
	}
	r.incidents[v.ID] = v
	return nil
}
func (r *MemoryRepository) GetIncident(id string) (model.Incident, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.incidents[id]
	if !ok {
		return model.Incident{}, model.ErrNotFound
	}
	return v, nil
}
func (r *MemoryRepository) UpdateIncident(v model.Incident) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.incidents[v.ID]; !ok {
		return model.ErrNotFound
	}
	r.incidents[v.ID] = v
	return nil
}
func (r *MemoryRepository) ListIncidents(open bool) []model.Incident {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Incident, 0, len(r.incidents))
	for _, v := range r.incidents {
		if open && !v.IsOpen() {
			continue
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
func (r *MemoryRepository) GetResponder(id string) (model.Responder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.responders[id]
	if !ok {
		return model.Responder{}, model.ErrNotFound
	}
	return v, nil
}
func (r *MemoryRepository) UpdateResponder(v model.Responder) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.responders[v.ID]; !ok {
		return model.ErrNotFound
	}
	r.responders[v.ID] = v
	return nil
}
func (r *MemoryRepository) ListResponders() []model.Responder {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Responder, 0, len(r.responders))
	for _, v := range r.responders {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (r *MemoryRepository) CreateAssignment(v model.Assignment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.assignments[v.ID]; ok {
		return model.ErrConflict
	}
	for _, existing := range r.assignments {
		if existing.ResponderID == v.ResponderID && existing.Status == model.AssignmentReleased {
			return model.ErrConflict
		}
	}
	r.assignments[v.ID] = v
	return nil
}
func (r *MemoryRepository) GetAssignment(id string) (model.Assignment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.assignments[id]
	if !ok {
		return model.Assignment{}, model.ErrNotFound
	}
	return v, nil
}
func (r *MemoryRepository) GetActiveAssignmentForIncident(id string) (model.Assignment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, v := range r.assignments {
		if v.IncidentID == id && v.IsActive() {
			return v, nil
		}
	}
	return model.Assignment{}, model.ErrNotFound
}
func (r *MemoryRepository) ListAssignmentsForIncident(id string) []model.Assignment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []model.Assignment{}
	for _, v := range r.assignments {
		if v.IncidentID == id {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AssignedAt.Before(out[j].AssignedAt) })
	return out
}
func (r *MemoryRepository) AddTimeline(v model.TimelineEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.timeline[v.IncidentID] = append(r.timeline[v.IncidentID], v)
	return nil
}
func (r *MemoryRepository) ListTimeline(id string) []model.TimelineEvent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := append([]model.TimelineEvent(nil), r.timeline[id]...)
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

func (r *MemoryRepository) ReplaceAssignment(v model.Assignment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.assignments[v.ID]; !ok {
		return model.ErrNotFound
	}
	r.assignments[v.ID] = v
	return nil
}

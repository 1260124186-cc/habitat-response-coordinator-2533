package dispatch

import (
	"errors"
	"example.com/habitat-response-coordinator/internal/model"
	"sync"
)

var ErrEmpty = errors.New("dispatch queue is empty")

type Item struct {
	Incident model.Incident
	Attempts int
}
type Queue struct {
	mu    sync.Mutex
	items []Item
}

func New() *Queue            { return &Queue{items: []Item{}} }
func (q *Queue) Push(i Item) { q.mu.Lock(); defer q.mu.Unlock(); q.items = append(q.items, i) }
func (q *Queue) Pop() (Item, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return Item{}, ErrEmpty
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, nil
}
func (q *Queue) Peek() (Item, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return Item{}, ErrEmpty
	}
	return q.items[0], nil
}
func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.items) }
func (q *Queue) Clear()   { q.mu.Lock(); defer q.mu.Unlock(); q.items = nil }
func (q *Queue) Snapshot() []Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]Item, len(q.items))
	copy(out, q.items)
	return out
}

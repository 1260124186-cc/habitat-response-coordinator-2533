package audit

import (
	"sync"
	"time"
)

type Entry struct {
	Action     string    `json:"action"`
	ResourceID string    `json:"resource_id"`
	Actor      string    `json:"actor"`
	Detail     string    `json:"detail"`
	At         time.Time `json:"at"`
}
type Log struct {
	mu      sync.RWMutex
	entries []Entry
}

func NewLog() *Log            { return &Log{entries: []Entry{}} }
func (l *Log) Append(e Entry) { l.mu.Lock(); defer l.mu.Unlock(); l.entries = append(l.entries, e) }
func (l *Log) List() []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}
func (l *Log) Count() int { l.mu.RLock(); defer l.mu.RUnlock(); return len(l.entries) }
func (l *Log) ForResource(id string) []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := []Entry{}
	for _, e := range l.entries {
		if e.ResourceID == id {
			out = append(out, e)
		}
	}
	return out
}

package telemetry

import (
	"fmt"
	"sync"
	"time"
)

type Span struct {
	Name       string
	StartedAt  time.Time
	FinishedAt time.Time
	Tags       map[string]string
	Err        string
}

func Start(name string, at time.Time) Span {
	return Span{Name: name, StartedAt: at, Tags: map[string]string{}}
}
func (s Span) Finish(at time.Time, err error) Span {
	s.FinishedAt = at
	if err != nil {
		s.Err = err.Error()
	}
	return s
}
func (s Span) Duration() time.Duration {
	if s.FinishedAt.IsZero() {
		return 0
	}
	return s.FinishedAt.Sub(s.StartedAt)
}
func (s Span) WithTag(k, v string) Span {
	copyTags := map[string]string{}
	for key, val := range s.Tags {
		copyTags[key] = val
	}
	copyTags[k] = v
	s.Tags = copyTags
	return s
}
func (s Span) String() string {
	return fmt.Sprintf("%s duration=%s error=%s", s.Name, s.Duration(), s.Err)
}

type Recorder struct {
	mu    sync.RWMutex
	spans []Span
}

func NewRecorder() *Recorder   { return &Recorder{spans: []Span{}} }
func (r *Recorder) Add(s Span) { r.mu.Lock(); defer r.mu.Unlock(); r.spans = append(r.spans, s) }
func (r *Recorder) List() []Span {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Span, len(r.spans))
	copy(out, r.spans)
	return out
}
func (r *Recorder) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.spans))
	for _, s := range r.spans {
		out = append(out, s.Name)
	}
	return out
}

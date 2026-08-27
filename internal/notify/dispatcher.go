package notify

import (
	"fmt"
	"sync"
	"time"
)

type Message struct {
	Topic      string
	IncidentID string
	Body       string
	At         time.Time
}
type Dispatcher interface{ Send(Message) error }
type MemoryDispatcher struct {
	mu       sync.Mutex
	messages []Message
}

func NewMemoryDispatcher() *MemoryDispatcher { return &MemoryDispatcher{messages: []Message{}} }
func (d *MemoryDispatcher) Send(m Message) error {
	if m.Topic == "" || m.IncidentID == "" {
		return fmt.Errorf("notification topic and incident are required")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.messages = append(d.messages, m)
	return nil
}
func (d *MemoryDispatcher) Messages() []Message {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]Message, len(d.messages))
	copy(out, d.messages)
	return out
}
func (d *MemoryDispatcher) ForIncident(id string) []Message {
	all := d.Messages()
	out := []Message{}
	for _, m := range all {
		if m.IncidentID == id {
			out = append(out, m)
		}
	}
	return out
}

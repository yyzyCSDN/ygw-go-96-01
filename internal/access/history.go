package access

import (
	"sort"
	"time"
)

type DoorEvent struct {
	At    int64
	ID    string
	Zone  string
	State string
	Kind  string
}

func (l *Latch) record(id, zone, state, kind string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, DoorEvent{
		At:    time.Now().UnixMilli(),
		ID:    id,
		Zone:  zone,
		State: state,
		Kind:  kind,
	})
}

func (l *Latch) Events(limit int) []DoorEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]DoorEvent, len(l.events))
	copy(out, l.events)
	sort.Slice(out, func(i, j int) bool { return out[i].At < out[j].At })
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

func (l *Latch) OpenCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, d := range l.doors {
		if d.IsOpen() {
			count++
		}
	}
	return count
}

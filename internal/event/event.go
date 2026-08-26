package event

import (
	"sync"
	"time"
)

type Event struct {
	At      int64
	Type    string
	Zone    string
	Payload string
}

type Bus struct {
	mu   sync.RWMutex
	subs map[string][]chan Event
	seq  uint64
}

func NewBus() *Bus {
	return &Bus{subs: make(map[string][]chan Event)}
}

func (b *Bus) Publish(e Event) uint64 {
	b.mu.Lock()
	b.seq++
	seq := b.seq
	e.At = time.Now().UnixMilli()
	for _, ch := range b.subs[e.Type] {
		select {
		case ch <- e:
		default:
		}
	}
	b.mu.Unlock()
	return seq
}

func (b *Bus) Subscribe(types ...string) (<-chan Event, func()) {
	ch := make(chan Event, 32)
	b.mu.Lock()
	if len(types) == 0 {
		types = []string{"*"}
	}
	for _, t := range types {
		b.subs[t] = append(b.subs[t], ch)
	}
	b.mu.Unlock()
	cancel := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		for _, t := range types {
			list := b.subs[t]
			filtered := list[:0]
			for _, item := range list {
				if item != ch {
					filtered = append(filtered, item)
				}
			}
			if len(filtered) == 0 {
				delete(b.subs, t)
			} else {
				b.subs[t] = filtered
			}
		}
	}
	return ch, cancel
}

func (b *Bus) Seq() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seq
}

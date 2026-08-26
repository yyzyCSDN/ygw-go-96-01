package env

import (
	"fmt"
	"sync"
	"time"
)

type sample struct {
	at time.Time
}

type Store struct {
	mu        sync.RWMutex
	zones     map[string]Env
	live      map[string]Env
	doors     map[string]DoorState
	overrides map[string]time.Time
	seq       map[string]uint64
	samples   map[string][]sample
	current   Env
}

func NewStore() *Store {
	return &Store{
		zones:     make(map[string]Env),
		live:      make(map[string]Env),
		doors:     make(map[string]DoorState),
		overrides: make(map[string]time.Time),
		seq:       make(map[string]uint64),
		samples:   make(map[string][]sample),
	}
}

func (s *Store) Update(e Env) error {
	if e.Zone == "" {
		return fmt.Errorf("env zone must not be empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Persist per-zone state so concurrent updates from different zones no
	// longer clobber one another. Each zone keeps its own latest sample, while
	// s.current tracks the most recently ingested sample overall.
	s.zones[e.Zone] = e
	s.live[e.Zone] = e
	s.current = e
	return nil
}

func (s *Store) Zone(zone string) (Env, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.zones[zone]
	return e, ok
}

func (s *Store) Zones() []Env {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Env, 0, len(s.zones))
	for _, e := range s.zones {
		out = append(out, e)
	}
	return out
}

func (s *Store) Latest() Env {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *Store) SetState(zone string, st State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.zones[zone]
	if !ok {
		return fmt.Errorf("zone %s not found", zone)
	}
	e.State = st
	s.zones[zone] = e
	s.live[zone] = e
	return nil
}

func (s *Store) IsStable(zone string, window time.Duration) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	history := s.samples[zone]
	if len(history) < 2 {
		return false
	}
	newest := history[len(history)-1]
	return time.Since(newest.at) >= window
}

func (s *Store) SetOverride(zone string, active bool, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !active {
		delete(s.overrides, zone)
		return
	}
	s.overrides[zone] = until
}

func (s *Store) ShouldAutoClose(zone string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	until, ok := s.overrides[zone]
	if ok && time.Now().Before(until) {
		return false
	}
	return true
}

func (s *Store) ApplyDoorState(id string, st DoorState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch st {
	case DoorLocked, DoorOpening, DoorOpen, DoorClosing:
	default:
		return fmt.Errorf("unknown door state %q", st)
	}
	s.doors[id] = st
	return nil
}

func (s *Store) DoorState(id string) DoorState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.doors[id]
}

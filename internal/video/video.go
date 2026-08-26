package video

import (
	"context"
	"fmt"
	"sync"
)

type LinkageState string

const (
	Idle     LinkageState = "idle"
	Tracking LinkageState = "tracking"
	Released LinkageState = "released"
)

type Recorder interface {
	Append(ctx context.Context, kind, zone, detail string) error
}

type Linkage struct {
	mu     sync.Mutex
	cams   map[string][]Camera
	states map[string]LinkageState
	active map[string]string
	rec    Recorder
}

func NewLinkage(rec Recorder) *Linkage {
	return &Linkage{
		cams:   make(map[string][]Camera),
		states: make(map[string]LinkageState),
		active: make(map[string]string),
		rec:    rec,
	}
}

func (l *Linkage) RegisterCamera(c Camera) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if c.ID == "" || c.Zone == "" {
		return fmt.Errorf("camera must have id and zone")
	}
	list := l.cams[c.Zone]
	for _, existing := range list {
		if existing.ID == c.ID {
			return nil
		}
	}
	l.cams[c.Zone] = append(list, c)
	return nil
}

func (l *Linkage) SwitchByEvent(ctx context.Context, zone, event string) (string, error) {
	l.mu.Lock()
	list := l.cams[zone]
	var picked string
	for _, c := range list {
		if c.Online {
			picked = c.ID
			break
		}
	}
	if picked == "" {
		l.mu.Unlock()
		return "", fmt.Errorf("no online camera in zone %s", zone)
	}
	l.states[zone] = Tracking
	l.active[zone] = picked
	l.mu.Unlock()
	if l.rec != nil {
		_ = l.rec.Append(ctx, "video.track", zone, picked+" "+event)
	}
	return picked, nil
}

func (l *Linkage) Release(zone string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.states[zone] != Tracking {
		return nil
	}
	l.states[zone] = Released
	delete(l.active, zone)
	return nil
}

func (l *Linkage) State(zone string) LinkageState {
	l.mu.Lock()
	defer l.mu.Unlock()
	st := l.states[zone]
	if st == "" {
		return Idle
	}
	return st
}

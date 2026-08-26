package access

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"substationmonitor/internal/env"
)

var ErrConfirmTimeout = errors.New("door confirm timed out")

type Request struct {
	ID   string
	Zone string
}

type Access struct {
	latch *Latch
}

func NewAccess(latch *Latch) *Access {
	return &Access{latch: latch}
}

func (a *Access) Request(ctx context.Context, req Request, timeout time.Duration) error {
	return a.latch.Request(ctx, req, timeout)
}

func (a *Access) Confirm(id string) error {
	return a.latch.Confirm(id)
}

func (a *Access) ManualOpen(req Request) error {
	return a.latch.ManualOpen(req)
}

func (a *Access) RunAuto() ([]string, error) {
	return a.latch.RunAuto()
}

type Latch struct {
	mu       sync.Mutex
	doors    map[string]*Door
	confirms map[string]chan struct{}
	events   []DoorEvent
	store    *env.Store
	video    DoorLinkage
}

type DoorLinkage interface {
	SwitchByEvent(ctx context.Context, zone, event string) (string, error)
	Release(zone string) error
}

func NewLatch(store *env.Store, video DoorLinkage) *Latch {
	return &Latch{
		doors:    make(map[string]*Door),
		confirms: make(map[string]chan struct{}),
		store:    store,
		video:    video,
	}
}

func (l *Latch) Request(ctx context.Context, req Request, timeout time.Duration) error {
	l.mu.Lock()
	d := l.doors[req.ID]
	if d == nil {
		d = &Door{ID: req.ID, Zone: req.Zone, State: env.DoorLocked}
		l.doors[req.ID] = d
	}
	if d.State != env.DoorLocked {
		l.mu.Unlock()
		return fmt.Errorf("door %s is not locked", req.ID)
	}
	d.State = env.DoorOpening
	d.Since = time.Now()
	l.mu.Unlock()
	l.record(req.ID, req.Zone, "opening", "request")
	_ = l.store.ApplyDoorState(req.ID, env.DoorOpening)
	confirm := make(chan struct{})
	l.mu.Lock()
	l.confirms[req.ID] = confirm
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.confirms, req.ID)
		l.mu.Unlock()
	}()
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-confirm:
		l.mu.Lock()
		d.State = env.DoorOpen
		d.Since = time.Now()
		l.mu.Unlock()
		l.record(req.ID, req.Zone, "open", "confirm")
		_ = l.store.ApplyDoorState(req.ID, env.DoorOpen)
		if l.video != nil {
			_, _ = l.video.SwitchByEvent(ctx, req.Zone, "door.open")
		}
		return nil
	case <-waitCtx.Done():
		l.mu.Lock()
		d.State = env.DoorLocked
		l.mu.Unlock()
		l.record(req.ID, req.Zone, "locked", "timeout")
		if err := l.store.ApplyDoorState(req.ID, env.DoorLocked); err != nil {
			return err
		}
		return ErrConfirmTimeout
	}
}

func (l *Latch) Confirm(id string) error {
	l.mu.Lock()
	ch := l.confirms[id]
	l.mu.Unlock()
	if ch == nil {
		return fmt.Errorf("door %s has no pending open request", id)
	}
	select {
	case ch <- struct{}{}:
		return nil
	default:
		return fmt.Errorf("door %s confirm lost", id)
	}
}

func (l *Latch) ManualOpen(req Request) error {
	l.mu.Lock()
	d := l.doors[req.ID]
	if d == nil {
		d = &Door{ID: req.ID, Zone: req.Zone, State: env.DoorLocked}
		l.doors[req.ID] = d
	}
	d.State = env.DoorOpen
	d.Manual = true
	d.Since = time.Now()
	l.mu.Unlock()
	l.record(req.ID, req.Zone, "open", "manual")
	l.store.SetOverride(req.Zone, true, time.Now().Add(5*time.Minute))
	_ = l.store.ApplyDoorState(req.ID, env.DoorOpen)
	if l.video != nil {
		_, _ = l.video.SwitchByEvent(context.Background(), req.Zone, "door.manual")
	}
	return nil
}

func (l *Latch) RunAuto() ([]string, error) {
	l.mu.Lock()
	var targets []*Door
	for _, d := range l.doors {
		if d.State == env.DoorOpen {
			targets = append(targets, d)
		}
	}
	l.mu.Unlock()
	var closed []string
	for _, d := range targets {
		if !l.store.ShouldAutoClose(d.Zone) {
			continue
		}
		l.mu.Lock()
		d.State = env.DoorClosing
		l.mu.Unlock()
		l.record(d.ID, d.Zone, "closing", "auto")
		_ = l.store.ApplyDoorState(d.ID, env.DoorClosing)
		time.Sleep(10 * time.Millisecond)
		l.mu.Lock()
		d.State = env.DoorLocked
		d.Manual = false
		l.mu.Unlock()
		l.record(d.ID, d.Zone, "locked", "auto")
		_ = l.store.ApplyDoorState(d.ID, env.DoorLocked)
		if l.video != nil {
			_ = l.video.Release(d.Zone)
		}
		closed = append(closed, d.ID)
	}
	return closed, nil
}

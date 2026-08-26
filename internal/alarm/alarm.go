package alarm

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"substationmonitor/internal/env"
)

type State string

const (
	Normal    State = "normal"
	Alerted   State = "alerted"
	Confirmed State = "confirmed"
	Restored  State = "restored"
)

var ErrConfirmTimeout = errors.New("alarm confirmation timed out")

type ZoneState interface {
	Zone(zone string) (env.Env, bool)
	Zones() []env.Env
	Latest() env.Env
	SetState(zone string, st env.State) error
	IsStable(zone string, window time.Duration) bool
	Recover(entries []env.Env) error
}

type PowerController interface {
	PowerOff(ctx context.Context, zone string) error
	PowerReset(ctx context.Context, zone string) error
}

type Recorder interface {
	Append(ctx context.Context, kind, zone, detail string) error
}

type Manager struct {
	store       ZoneState
	power       PowerController
	rec         Recorder
	mu          sync.Mutex
	states      map[string]State
	cached      map[string]env.Env
	seq         map[string]uint64
	active      map[string]bool
	confirmed   map[string]bool
	confirmedAt map[string]int64
	window      time.Duration
}

func NewManager(store ZoneState, power PowerController, rec Recorder) *Manager {
	return &Manager{
		store:       store,
		power:       power,
		rec:         rec,
		states:      make(map[string]State),
		cached:      make(map[string]env.Env),
		seq:         make(map[string]uint64),
		active:      make(map[string]bool),
		confirmed:   make(map[string]bool),
		confirmedAt: make(map[string]int64),
		window:      3 * time.Second,
	}
}

func (m *Manager) Evaluate(ctx context.Context, e env.Env) error {
	m.mu.Lock()
	if e.Seq > 0 && e.Seq <= m.seq[e.Zone] {
		m.mu.Unlock()
		return nil
	}
	if e.Seq > 0 {
		m.seq[e.Zone] = e.Seq
	}
	state := m.states[e.Zone]
	if state == "" {
		state = Normal
	}
	m.cached[e.Zone] = e
	if !env.ThresholdHit(e) {
		if state != Normal {
			if m.active[e.Zone] {
				// Fire linkage is latched: a clearing sample must not auto
				// restore power or flip state. A flapping smoke detector
				// would otherwise re-energize and re-cut the same circuit on
				// every cycle, repeatedly issuing power commands and
				// chattering the device. The same alarm links exactly once;
				// only an explicit Restore clears a fire linkage.
				m.mu.Unlock()
				return nil
			}
			m.states[e.Zone] = Normal
			if m.rec != nil {
				_ = m.rec.Append(ctx, "alarm.restored", e.Zone, e.Zone)
			}
		}
		m.mu.Unlock()
		return nil
	}
	if state == Normal {
		m.states[e.Zone] = Alerted
		if m.rec != nil {
			_ = m.rec.Append(ctx, "alarm.alert", e.Zone, e.Zone)
		}
	}
	if e.Smoke {
		// Fire linkage latches on the first smoke hit. A subsequent smoke
		// sample for a zone whose circuit is already cut must not re-issue
		// PowerOff or append a second alarm.poweroff record — that is how a
		// flapping detector caused repeated power commands and device
		// chatter. The alarm links exactly once until Restore clears it.
		if m.active[e.Zone] {
			m.mu.Unlock()
			return nil
		}
		m.active[e.Zone] = true
		m.mu.Unlock()
		if err := m.power.PowerOff(ctx, e.Zone); err != nil {
			m.mu.Lock()
			m.active[e.Zone] = false
			m.mu.Unlock()
			return fmt.Errorf("power off failed: %w", err)
		}
		m.mu.Lock()
		_ = m.store.SetState(e.Zone, env.StatePoweredOff)
		if m.rec != nil {
			_ = m.rec.Append(ctx, "alarm.poweroff", e.Zone, e.Zone)
		}
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) Confirm(ctx context.Context, zone string, timeout time.Duration) error {
	m.mu.Lock()
	if m.states[zone] != Alerted {
		m.mu.Unlock()
		return fmt.Errorf("zone %s is not alerted", zone)
	}
	m.mu.Unlock()
	stable := make(chan struct{}, 1)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(20 * time.Millisecond):
				if m.store.IsStable(zone, m.window) {
					select {
					case stable <- struct{}{}:
					default:
					}
					return
				}
			}
		}
	}()
	select {
	case <-stable:
		m.mu.Lock()
		m.states[zone] = Confirmed
		m.confirmed[zone] = true
		m.confirmedAt[zone] = time.Now().UnixMilli()
		m.mu.Unlock()
		if m.rec != nil {
			_ = m.rec.Append(ctx, "alarm.confirm", zone, zone)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(timeout):
		return ErrConfirmTimeout
	}
}

func (m *Manager) Restore(ctx context.Context, zone string) error {
	m.mu.Lock()
	m.active[zone] = false
	m.confirmed[zone] = false
	delete(m.confirmedAt, zone)
	m.states[zone] = Normal
	m.mu.Unlock()
	if err := m.power.PowerReset(ctx, zone); err != nil {
		return fmt.Errorf("power reset failed: %w", err)
	}
	_ = m.store.SetState(zone, env.StateNormal)
	if m.rec != nil {
		_ = m.rec.Append(ctx, "alarm.restore", zone, zone)
	}
	return nil
}

func (m *Manager) Recover(ctx context.Context, snapshot []env.Env) error {
	if err := m.store.Recover(snapshot); err != nil {
		return err
	}
	zones := m.store.Zones()
	for _, e := range zones {
		if err := m.Evaluate(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

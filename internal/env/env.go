package env

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type State string

const (
	StateNormal     State = "normal"
	StateWarning    State = "warning"
	StateAlarm      State = "alarm"
	StateRestoring  State = "restoring"
	StatePoweredOff State = "powered_off"
)

type DoorState string

const (
	DoorLocked  DoorState = "locked"
	DoorOpening DoorState = "opening"
	DoorOpen    DoorState = "open"
	DoorClosing DoorState = "closing"
)

type Env struct {
	ID        string
	Zone      string
	Room      string
	Temp      float64
	Humidity  float64
	Flood     bool
	Smoke     bool
	State     State
	Seq       uint64
	UpdatedAt time.Time
}

type Evaluator interface {
	Evaluate(ctx context.Context, e Env) error
}

type Recorder interface {
	Append(ctx context.Context, kind, zone, detail string) error
	BeginCycle() error
	EndCycle() error
}

type Monitor struct {
	store *Store
	eval  Evaluator
	rec   Recorder
	mu    sync.Mutex
	next  uint64
}

func NewMonitor(store *Store, eval Evaluator, rec Recorder) *Monitor {
	return &Monitor{store: store, eval: eval, rec: rec, next: 1}
}

func (m *Monitor) nextSeq(zone string) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	seq := m.next
	m.next++
	return seq
}

func (m *Monitor) prepare(e Env) Env {
	if e.Seq == 0 {
		e.Seq = m.nextSeq(e.Zone)
	}
	if e.UpdatedAt.IsZero() {
		e.UpdatedAt = time.Now()
	}
	return e
}

func (m *Monitor) Sample(ctx context.Context, e Env) error {
	return m.SampleBatch(ctx, []Env{e})
}

func (m *Monitor) SampleBatch(ctx context.Context, items []Env) error {
	if m.rec != nil {
		if err := m.rec.BeginCycle(); err != nil {
			return err
		}
	}
	for i := range items {
		e := m.prepare(items[i])
		if err := m.store.Update(e); err != nil {
			return err
		}
		if m.rec != nil {
			if err := m.rec.Append(ctx, "env.sample", e.Zone, SampleText(e)); err != nil {
				return err
			}
		}
		if m.eval != nil {
			if err := m.eval.Evaluate(ctx, e); err != nil {
				return err
			}
		}
	}
	if m.rec != nil {
		if err := m.rec.EndCycle(); err != nil {
			return err
		}
	}
	return nil
}

func (m *Monitor) TriggerSmoke(ctx context.Context, e Env) error {
	e = m.prepare(e)
	e.Smoke = true
	if st, ok := m.store.Zone(e.Zone); ok && st.State == StatePoweredOff && st.Smoke {
		return nil
	}
	if err := m.store.Update(e); err != nil {
		return err
	}
	if m.rec != nil {
		_ = m.rec.BeginCycle()
		_ = m.rec.Append(ctx, "env.smoke", e.Zone, e.ID)
		_ = m.rec.EndCycle()
	}
	if m.eval != nil {
		if err := m.eval.Evaluate(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

func SampleText(e Env) string {
	return fmt.Sprintf("%s temp=%.1f hum=%.1f flood=%t smoke=%t", e.Room, e.Temp, e.Humidity, e.Flood, e.Smoke)
}

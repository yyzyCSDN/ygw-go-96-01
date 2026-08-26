package env_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"substationmonitor/internal/alarm"
	"substationmonitor/internal/env"
	"substationmonitor/internal/record"
)

type countingPower struct {
	mu      sync.Mutex
	zones   map[string]int
	powered map[string]bool
}

func newCountingPower() *countingPower {
	return &countingPower{zones: make(map[string]int), powered: make(map[string]bool)}
}

func (c *countingPower) PowerOff(ctx context.Context, zone string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zones[zone]++
	c.powered[zone] = false
	return nil
}

func (c *countingPower) PowerReset(ctx context.Context, zone string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.powered[zone] = true
	return nil
}

func (c *countingPower) Count(zone string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.zones[zone]
}

func TestStaleEventDoesNotOverrideNewState(t *testing.T) {
	rec, err := record.NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := env.NewStore()
	power := newCountingPower()
	mgr := alarm.NewManager(store, power, rec)
	mon := env.NewMonitor(store, mgr, rec)
	ctx := context.Background()
	now := time.Now()
	if err := mon.Sample(ctx, env.Env{ID: "s1", Zone: "z1", Room: "主变室", Temp: 22, Humidity: 48, Seq: 5, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := mon.Sample(ctx, env.Env{ID: "s1", Zone: "z1", Room: "主变室", Temp: 38, Humidity: 90, Smoke: true, Seq: 3, UpdatedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	st, ok := store.Zone("z1")
	if !ok {
		t.Fatalf("zone z1 missing")
	}
	if st.Temp != 22 || st.Smoke {
		t.Fatalf("stale event must not override newer state, got %+v", st)
	}
	zs, ok := mgr.ZoneSummary("z1")
	if !ok || zs.State != alarm.Normal {
		t.Fatalf("stale event must not raise an alert, got %+v", zs)
	}
}

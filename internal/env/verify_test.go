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

func TestConfirmTimeoutNotTreatedAsSuccess(t *testing.T) {
	rec, err := record.NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := env.NewStore()
	power := newCountingPower()
	mgr := alarm.NewManager(store, power, rec)
	mon := env.NewMonitor(store, mgr, rec)
	ctx := context.Background()
	if err := mon.Sample(ctx, env.Env{ID: "s1", Zone: "z1", Room: "主变室", Temp: 38, Humidity: 50, UpdatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	zs, ok := mgr.ZoneSummary("z1")
	if !ok || zs.State != alarm.Alerted {
		t.Fatalf("zone must be alerted before confirmation, got %+v", zs)
	}
	err = mgr.Confirm(ctx, "z1", 30*time.Millisecond)
	if err == nil {
		t.Fatalf("confirmation timeout must not be treated as success")
	}
	zs, ok = mgr.ZoneSummary("z1")
	if !ok || zs.State == alarm.Confirmed {
		t.Fatalf("zone must stay alerted when confirmation times out, got %+v", zs)
	}
}

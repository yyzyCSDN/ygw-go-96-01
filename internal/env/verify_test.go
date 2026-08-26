package env_test

import (
	"context"
	"sync"
	"testing"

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

func TestDuplicateAlarmActionIgnored(t *testing.T) {
	rec, err := record.NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := env.NewStore()
	power := newCountingPower()
	mgr := alarm.NewManager(store, power, rec)
	mon := env.NewMonitor(store, mgr, rec)
	ctx := context.Background()
	e := env.Env{ID: "s1", Zone: "z1", Room: "主变室", Temp: 28, Humidity: 55}
	if err := mon.TriggerSmoke(ctx, e); err != nil {
		t.Fatal(err)
	}
	if err := mon.TriggerSmoke(ctx, e); err != nil {
		t.Fatal(err)
	}
	if got := power.Count("z1"); got != 1 {
		t.Fatalf("the same alarm must dispatch exactly once, got %d", got)
	}
}

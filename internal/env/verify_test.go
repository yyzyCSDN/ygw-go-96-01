package env_test

import (
	"context"
	"fmt"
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

func TestZoneStateConcurrentNoOverwrite(t *testing.T) {
	rec, err := record.NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := env.NewStore()
	power := newCountingPower()
	mgr := alarm.NewManager(store, power, rec)
	mon := env.NewMonitor(store, mgr, rec)
	ctx := context.Background()
	const zones = 8
	var wg sync.WaitGroup
	for i := 0; i < zones; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			zone := fmt.Sprintf("z%02d", i)
			_ = mon.Sample(ctx, env.Env{ID: zone + "-s", Zone: zone, Room: "r" + zone, Temp: 22, Humidity: 50, Smoke: i%2 == 0, UpdatedAt: time.Now()})
		}(i)
	}
	wg.Wait()
	for i := 0; i < zones; i++ {
		zone := fmt.Sprintf("z%02d", i)
		if _, ok := store.Zone(zone); !ok {
			t.Fatalf("zone %s state was lost by concurrent writes", zone)
		}
	}
	for i := 0; i < zones; i += 2 {
		zone := fmt.Sprintf("z%02d", i)
		if got := power.Count(zone); got != 1 {
			t.Fatalf("zone %s expected exactly one linkage, got %d", zone, got)
		}
	}
}

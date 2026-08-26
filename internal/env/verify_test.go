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

func TestRecoveryRebuildsFromLiveRoomState(t *testing.T) {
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
	if err := mon.Sample(ctx, env.Env{ID: "s1", Zone: "z1", Room: "主变室", Temp: 24, Humidity: 50, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := mon.Sample(ctx, env.Env{ID: "s2", Zone: "z2", Room: "电容器室", Temp: 23, Humidity: 48, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	snapshot := []env.Env{
		{Zone: "z1", Room: "主变室", Temp: 62, Humidity: 90, Smoke: true, State: env.StateAlarm, Seq: 900, UpdatedAt: now.Add(-time.Hour)},
		{Zone: "z2", Room: "电容器室", Temp: 24, Humidity: 48, State: env.StateNormal, Seq: 901, UpdatedAt: now.Add(-time.Hour)},
	}
	if err := mgr.Recover(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	st, ok := store.Zone("z1")
	if !ok {
		t.Fatalf("zone z1 missing after recovery")
	}
	if st.Temp != 24 || st.Smoke {
		t.Fatalf("recovery must keep live room state, got %+v", st)
	}
	zs, ok := mgr.ZoneSummary("z1")
	if !ok || zs.State != alarm.Normal {
		t.Fatalf("a restored room must not be re-alerted after recovery, got %+v", zs)
	}
}

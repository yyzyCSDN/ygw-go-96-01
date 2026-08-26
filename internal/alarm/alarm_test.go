package alarm

import (
	"context"
	"sync"
	"testing"
	"time"

	"substationmonitor/internal/env"
)

// fakePower records every power action keyed by zone so tests can assert that
// each zone's linkage is preserved under concurrent reporting.
type fakePower struct {
	mu       sync.Mutex
	off      map[string]int
	reset    map[string]int
	offOrder []string
}

func newFakePower() *fakePower {
	return &fakePower{off: make(map[string]int), reset: make(map[string]int)}
}

func (f *fakePower) PowerOff(ctx context.Context, zone string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.off[zone]++
	f.offOrder = append(f.offOrder, zone)
	return nil
}

func (f *fakePower) PowerReset(ctx context.Context, zone string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reset[zone]++
	return nil
}

type noopRecorder struct{}

func (noopRecorder) Append(ctx context.Context, kind, zone, detail string) error { return nil }

// TestConcurrentSmokeEachZoneKeepsLinkage reproduces the reported bug: several
// zones report smoke events concurrently. Before the fix, the Manager read a
// shared Latest() snapshot, so all goroutines acted on whichever zone wrote
// last and some zones' PowerOff (fan linkage) was lost. After the fix each
// zone must receive exactly one PowerOff.
func TestConcurrentSmokeEachZoneKeepsLinkage(t *testing.T) {
	store := env.NewStore()
	power := newFakePower()
	mgr := NewManager(store, power, noopRecorder{})
	mon := env.NewMonitor(store, mgr, nil)

	ctx := context.Background()
	// Seed zones in the normal state.
	for _, z := range []string{"z1", "z2", "z3", "z4"} {
		if err := mon.Sample(ctx, env.Env{Zone: z, Room: z, Temp: 20}); err != nil {
			t.Fatalf("seed %s: %v", z, err)
		}
	}

	var wg sync.WaitGroup
	for _, z := range []string{"z1", "z2", "z3", "z4"} {
		z := z
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = mon.TriggerSmoke(ctx, env.Env{Zone: z, Room: z})
		}()
	}
	wg.Wait()

	// Give any deferred evaluation a moment to settle.
	time.Sleep(50 * time.Millisecond)

	power.mu.Lock()
	defer power.mu.Unlock()
	for _, z := range []string{"z1", "z2", "z3", "z4"} {
		if power.off[z] != 1 {
			t.Fatalf("zone %s expected 1 PowerOff, got %d (off=%v)", z, power.off[z], power.off)
		}
	}
}

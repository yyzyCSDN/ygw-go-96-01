package env

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestStoreConcurrentZoneUpdatesPreserved(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	// Seed all zones first so they exist, as the monitor expects.
	for z := 1; z <= 3; z++ {
		e := Env{Zone: "z" + strconv.Itoa(z), Room: "r" + strconv.Itoa(z)}
		e.Seq = 1
		e.UpdatedAt = time.Now()
		if err := s.Update(e); err != nil {
			t.Fatalf("seed z%d: %v", z, err)
		}
	}

	// Concurrent reporters, each writing only its own zone many times.
	var wg sync.WaitGroup
	for z := 1; z <= 3; z++ {
		zone := "z" + strconv.Itoa(z)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				e := Env{Zone: zone, Room: zone, Temp: float64(i), Seq: uint64(i + 100)}
				e.UpdatedAt = time.Now()
				_ = s.Update(e)
			}
		}()
	}
	wg.Wait()
	_ = ctx

	// Every zone must still be present with a value from its own writer.
	for z := 1; z <= 3; z++ {
		zone := "z" + strconv.Itoa(z)
		e, ok := s.Zone(zone)
		if !ok {
			t.Fatalf("zone %s missing after concurrent updates", zone)
		}
		if e.Zone != zone {
			t.Fatalf("zone %s stored under wrong key: %+v", zone, e)
		}
	}
	if got := len(s.Zones()); got != 3 {
		t.Fatalf("expected 3 zones, got %d", got)
	}
}

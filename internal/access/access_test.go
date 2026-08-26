package access

import (
	"context"
	"testing"
	"time"

	"substationmonitor/internal/env"
)

// fakeLinkage records video linkage calls so tests can assert on them.
type fakeLinkage struct {
	releases []string
}

func (f *fakeLinkage) SwitchByEvent(context.Context, string, string) (string, error) {
	return "", nil
}

func (f *fakeLinkage) Release(zone string) error {
	f.releases = append(f.releases, zone)
	return nil
}

// TestRunAuto_SkipsManuallyOpenedDoor reproduces the on-site/manual vs auto
// contention: a door opened by on-site staff (ManualOpen) must NOT be closed
// by the periodic auto-close sweep while manual control is in effect.
func TestRunAuto_SkipsManuallyOpenedDoor(t *testing.T) {
	store := env.NewStore()
	latch := NewLatch(store, nil)

	if err := latch.ManualOpen(Request{ID: "d1", Zone: "z1"}); err != nil {
		t.Fatalf("ManualOpen: %v", err)
	}

	closed, err := latch.RunAuto()
	if err != nil {
		t.Fatalf("RunAuto: %v", err)
	}
	if len(closed) != 0 {
		t.Fatalf("auto closed a manually held door: %v", closed)
	}

	latch.mu.Lock()
	d := latch.doors["d1"]
	latch.mu.Unlock()
	if d.State != env.DoorOpen {
		t.Fatalf("manual door state = %q, want open (auto should have yielded)", d.State)
	}
	if !d.Manual {
		t.Fatalf("manual flag cleared by auto sweep; should remain set while on-site control is in effect")
	}
	if got := store.DoorState("d1"); got != env.DoorOpen {
		t.Fatalf("store door state = %q, want open", got)
	}
}

// TestRunAuto_ClosesAutoOpenedDoor ensures the auto sweep still closes doors
// opened through the normal request/confirm path, i.e. that yielding to
// manual control does not suppress legitimate auto-close of other doors.
func TestRunAuto_ClosesAutoOpenedDoor(t *testing.T) {
	store := env.NewStore()
	link := &fakeLinkage{}
	latch := NewLatch(store, link)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- latch.Request(ctx, Request{ID: "d2", Zone: "z2"}, 2*time.Second)
	}()

	// Wait for Request to reach its confirm wait, then confirm it.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := latch.Confirm("d2"); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("Request: %v", err)
	}

	closed, err := latch.RunAuto()
	if err != nil {
		t.Fatalf("RunAuto: %v", err)
	}
	if len(closed) != 1 || closed[0] != "d2" {
		t.Fatalf("closed = %v, want [d2]", closed)
	}

	latch.mu.Lock()
	d := latch.doors["d2"]
	latch.mu.Unlock()
	if d.State != env.DoorLocked {
		t.Fatalf("auto-opened door state = %q, want locked", d.State)
	}
	if d.Manual {
		t.Fatalf("manual flag should be clear after auto close")
	}
	if got := store.DoorState("d2"); got != env.DoorLocked {
		t.Fatalf("store door state = %q, want locked", got)
	}
}

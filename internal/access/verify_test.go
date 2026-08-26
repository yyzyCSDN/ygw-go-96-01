package access_test

import (
	"testing"

	"substationmonitor/internal/access"
	"substationmonitor/internal/env"
)

func TestLocalDoorOverrideStopsAuto(t *testing.T) {
	store := env.NewStore()
	latch := access.NewLatch(store, nil)
	if err := latch.ManualOpen(access.Request{ID: "d1", Zone: "z1"}); err != nil {
		t.Fatal(err)
	}
	closed, err := latch.RunAuto()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range closed {
		if id == "d1" {
			t.Fatalf("auto close must not close a locally opened door")
		}
	}
	open := false
	for _, v := range latch.Views() {
		if v.ID == "d1" && v.State == env.DoorOpen {
			open = true
		}
	}
	if !open {
		t.Fatalf("door must stay open after the auto pass")
	}
}

package record_test

import (
	"context"
	"testing"
	"time"

	"substationmonitor/internal/env"
	"substationmonitor/internal/record"
)

type stubEval struct{}

func (stubEval) Evaluate(ctx context.Context, e env.Env) error {
	return nil
}

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	rec, err := record.NewRecorder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := env.NewStore()
	mon := env.NewMonitor(store, stubEval{}, rec)
	ctx := context.Background()
	now := time.Now()
	items := []env.Env{
		{ID: "s1", Zone: "z1", Room: "主变室", Temp: 24, Humidity: 50, UpdatedAt: now},
		{ID: "s2", Zone: "z2", Room: "电容器室", Temp: 25, Humidity: 51, UpdatedAt: now},
		{ID: "s3", Zone: "z3", Room: "高压室", Temp: 26, Humidity: 52, UpdatedAt: now},
	}
	if err := mon.SampleBatch(ctx, items); err != nil {
		t.Fatal(err)
	}
	if got := rec.HandleCount(); got != 0 {
		t.Fatalf("record handles must be released after the write cycle, got %d", got)
	}
	entries, err := rec.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 records, got %d", len(entries))
	}
}

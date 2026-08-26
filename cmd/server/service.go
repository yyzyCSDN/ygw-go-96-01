package main

import (
	"context"
	"math"
	"time"

	"substationmonitor/internal/env"
	"substationmonitor/internal/event"
)

func (s *Server) runPeriodic(ctx context.Context) error {
	sampleTick := time.NewTicker(2 * time.Second)
	autoTick := time.NewTicker(3 * time.Second)
	reconcileTick := time.NewTicker(5 * time.Second)
	rotateTick := time.NewTicker(30 * time.Second)
	defer sampleTick.Stop()
	defer autoTick.Stop()
	defer reconcileTick.Stop()
	defer rotateTick.Stop()
	cycle := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-sampleTick.C:
			cycle++
			zones := s.store.Zones()
			for _, z := range zones {
				_ = s.actions.Heartbeat(z.Zone)
			}
			items := make([]env.Env, 0, len(zones))
			for _, z := range zones {
				delta := math.Sin(float64(cycle)*0.7+float64(len(z.Zone))) * 1.8
				items = append(items, env.Env{
					ID:        z.ID,
					Zone:      z.Zone,
					Room:      z.Room,
					Temp:      z.Temp + delta,
					Humidity:  z.Humidity + 0.4,
					UpdatedAt: time.Now(),
				})
			}
			if err := s.mon.SampleBatch(ctx, items); err == nil {
				for _, z := range items {
					s.bus.Publish(event.Event{Type: "env.updated", Zone: z.Zone, Payload: z.Room})
				}
			}
		case <-autoTick.C:
			closed, err := s.access.RunAuto()
			if err == nil {
				for _, id := range closed {
					s.bus.Publish(event.Event{Type: "door.closed", Zone: id, Payload: id})
				}
			}
		case <-reconcileTick.C:
			_ = s.dispatcher.DispatchAll(ctx)
		case <-rotateTick.C:
			_, _ = s.rec.Rotate()
			_, _ = s.rec.TrimArchives(3)
			for _, h := range s.actions.Health() {
				if !h.Online {
					_ = s.rec.Append(ctx, "fire.offline", h.Zone, h.Zone)
				}
			}
		}
	}
}

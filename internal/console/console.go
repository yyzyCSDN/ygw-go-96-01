package console

import (
	"sort"

	"substationmonitor/internal/access"
	"substationmonitor/internal/alarm"
	"substationmonitor/internal/env"
	"substationmonitor/internal/event"
	"substationmonitor/internal/fire"
	"substationmonitor/internal/record"
	"substationmonitor/internal/video"
)

type Console struct {
	store  *env.Store
	alarms *alarm.Manager
	latch  *access.Latch
	link   *video.Linkage
	fire   *fire.Actions
	rec    *record.Recorder
	bus    *event.Bus
}

func NewConsole(
	store *env.Store,
	alarms *alarm.Manager,
	latch *access.Latch,
	link *video.Linkage,
	actions *fire.Actions,
	rec *record.Recorder,
	bus *event.Bus,
) *Console {
	return &Console{
		store:  store,
		alarms: alarms,
		latch:  latch,
		link:   link,
		fire:   actions,
		rec:    rec,
		bus:    bus,
	}
}

func (c *Console) Summary() Summary {
	zones := c.store.Zones()
	sort.Slice(zones, func(i, j int) bool { return zones[i].Zone < zones[j].Zone })
	records, _ := c.rec.Query("", 50)
	return Summary{
		Zones:         zones,
		Latest:        c.store.Latest(),
		Alarms:        c.alarms.Summary(),
		Doors:         c.latch.Views(),
		Cameras:       c.link.Views(),
		Power:         c.fire.Views(),
		Records:       records,
		RecordHandles: c.rec.HandleCount(),
		Events:        c.bus.Seq(),
		EnvStats:      c.store.Stats(),
		AlarmCounts:   c.alarms.Counts(),
		OpenDoors:     c.latch.OpenCount(),
		Tracking:      c.link.LinkageCount(),
	}
}

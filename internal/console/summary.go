package console

import (
	"substationmonitor/internal/access"
	"substationmonitor/internal/alarm"
	"substationmonitor/internal/env"
	"substationmonitor/internal/fire"
	"substationmonitor/internal/record"
	"substationmonitor/internal/video"
)

type Summary struct {
	Zones         []env.Env
	Latest        env.Env
	Alarms        []alarm.ZoneSummary
	Doors         []access.DoorView
	Cameras       []video.CameraView
	Power         []fire.PowerView
	Records       []record.Entry
	RecordHandles int
	Events        uint64
	EnvStats      env.Stats
	AlarmCounts   alarm.Counts
	OpenDoors     int
	Tracking      int
}

func (c *Console) Zone(zone string) (env.Env, alarm.ZoneSummary, bool) {
	e, ok := c.store.Zone(zone)
	if !ok {
		return env.Env{}, alarm.ZoneSummary{}, false
	}
	summary, ok := c.alarms.ZoneSummary(zone)
	return e, summary, ok
}

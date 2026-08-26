package alarm

import (
	"sort"

	"substationmonitor/internal/env"
)

type ZoneSummary struct {
	Zone     string
	Room     string
	State    State
	Temp     float64
	Humidity float64
	Flood    bool
	Smoke    bool
	PowerOff bool
	Seq      uint64
}

func (m *Manager) Summary() []ZoneSummary {
	m.mu.Lock()
	defer m.mu.Unlock()
	zones := m.store.Zones()
	out := make([]ZoneSummary, 0, len(zones))
	for _, z := range zones {
		st := m.states[z.Zone]
		if st == "" {
			st = Normal
		}
		out = append(out, ZoneSummary{
			Zone:     z.Zone,
			Room:     z.Room,
			State:    st,
			Temp:     z.Temp,
			Humidity: z.Humidity,
			Flood:    z.Flood,
			Smoke:    z.Smoke,
			PowerOff: z.State == env.StatePoweredOff,
			Seq:      z.Seq,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Zone < out[j].Zone })
	return out
}

func (m *Manager) ZoneSummary(zone string) (ZoneSummary, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	z, ok := m.store.Zone(zone)
	if !ok {
		return ZoneSummary{}, false
	}
	st := m.states[zone]
	if st == "" {
		st = Normal
	}
	return ZoneSummary{
		Zone:     z.Zone,
		Room:     z.Room,
		State:    st,
		Temp:     z.Temp,
		Humidity: z.Humidity,
		Flood:    z.Flood,
		Smoke:    z.Smoke,
		PowerOff: z.State == env.StatePoweredOff,
		Seq:      z.Seq,
	}, true
}

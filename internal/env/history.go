package env

import "sort"

type Trend string

const (
	TrendRising  Trend = "rising"
	TrendFalling Trend = "falling"
	TrendFlat    Trend = "flat"
)

type ZoneHistory struct {
	Zone   string
	Room   string
	Trend  Trend
	Recent []Env
}

func (s *Store) Histories(limit int) []ZoneHistory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byZone := make(map[string][]Env)
	for _, e := range s.zones {
		byZone[e.Zone] = append(byZone[e.Zone], e)
	}
	out := make([]ZoneHistory, 0, len(byZone))
	for zone, list := range byZone {
		sort.Slice(list, func(i, j int) bool { return list[i].UpdatedAt.Before(list[j].UpdatedAt) })
		if limit > 0 && len(list) > limit {
			list = list[len(list)-limit:]
		}
		out = append(out, ZoneHistory{Zone: zone, Room: zoneRoom(list), Trend: ComputeTrend(list), Recent: list})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Zone < out[j].Zone })
	return out
}

func zoneRoom(list []Env) string {
	if len(list) == 0 {
		return ""
	}
	return list[len(list)-1].Room
}

func ComputeTrend(list []Env) Trend {
	if len(list) < 2 {
		return TrendFlat
	}
	first := list[0].Temp
	last := list[len(list)-1].Temp
	if last-first > 0.5 {
		return TrendRising
	}
	if first-last > 0.5 {
		return TrendFalling
	}
	return TrendFlat
}

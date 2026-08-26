package env

type Stats struct {
	Zones        int
	PoweredOff   int
	SmokeActive  int
	FloodActive  int
	OverTemp     int
	OverHumidity int
}

func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var st Stats
	for _, e := range s.zones {
		st.Zones++
		if e.State == StatePoweredOff {
			st.PoweredOff++
		}
		if e.Smoke {
			st.SmokeActive++
		}
		if e.Flood {
			st.FloodActive++
		}
		if e.Temp >= TempAlertThreshold {
			st.OverTemp++
		}
		if e.Humidity >= HumidityAlertThreshold {
			st.OverHumidity++
		}
	}
	return st
}

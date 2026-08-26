package alarm

type Counts struct {
	Normal    int
	Alerted   int
	Confirmed int
	Restored  int
}

func (m *Manager) Counts() Counts {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out Counts
	for zone := range m.states {
		switch m.states[zone] {
		case Alerted:
			out.Alerted++
		case Confirmed:
			out.Confirmed++
		case Restored:
			out.Restored++
		default:
			out.Normal++
		}
	}
	return out
}

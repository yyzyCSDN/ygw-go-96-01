package fire

import "sort"

type PowerView struct {
	Zone    string
	Powered bool
	Fault   bool
}

func (a *Actions) Views() []PowerView {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]PowerView, 0, len(a.devices))
	for _, d := range a.devices {
		out = append(out, PowerView{Zone: d.Zone, Powered: d.Powered, Fault: d.Fault})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Zone < out[j].Zone })
	return out
}

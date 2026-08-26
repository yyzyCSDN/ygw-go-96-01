package access

import (
	"sort"

	"substationmonitor/internal/env"
)

type DoorView struct {
	ID     string
	Zone   string
	State  env.DoorState
	Manual bool
}

func (l *Latch) Views() []DoorView {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]DoorView, 0, len(l.doors))
	for _, d := range l.doors {
		out = append(out, DoorView{
			ID:     d.ID,
			Zone:   d.Zone,
			State:  d.State,
			Manual: d.Manual,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

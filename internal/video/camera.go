package video

type Camera struct {
	ID     string
	Zone   string
	Name   string
	Online bool
}

type CameraView struct {
	Zone   string
	Camera string
	State  LinkageState
}

func (l *Linkage) Views() []CameraView {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]CameraView, 0, len(l.states))
	for zone, st := range l.states {
		out = append(out, CameraView{Zone: zone, Camera: l.active[zone], State: st})
	}
	return out
}

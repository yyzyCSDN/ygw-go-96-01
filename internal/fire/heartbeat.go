package fire

import (
	"sort"
	"time"
)

type Health struct {
	Zone     string
	Powered  bool
	Fault    bool
	LastSeen int64
	Online   bool
}

func (a *Actions) Heartbeat(zone string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.devices[zone]
	if !ok {
		return errDeviceMissing
	}
	d.LastSeen = time.Now().UnixMilli()
	return nil
}

func (a *Actions) LastSeen(zone string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.devices[zone]
	if !ok {
		return 0, errDeviceMissing
	}
	return d.LastSeen, nil
}

func (a *Actions) Health() []Health {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]Health, 0, len(a.devices))
	now := time.Now().UnixMilli()
	for _, d := range a.devices {
		out = append(out, Health{
			Zone:     d.Zone,
			Powered:  d.Powered,
			Fault:    d.Fault,
			LastSeen: d.LastSeen,
			Online:   now-d.LastSeen < 15000,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Zone < out[j].Zone })
	return out
}

var errDeviceMissing = &deviceMissingError{}

type deviceMissingError struct{}

func (e *deviceMissingError) Error() string {
	return "fire device not registered"
}

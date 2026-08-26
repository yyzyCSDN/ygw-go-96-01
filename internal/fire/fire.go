package fire

import (
	"context"
	"fmt"
	"sync"
)

type Recorder interface {
	Append(ctx context.Context, kind, zone, detail string) error
}

type Device struct {
	Zone     string
	Powered  bool
	Fault    bool
	LastSeen int64
}

type Actions struct {
	mu      sync.Mutex
	devices map[string]*Device
	rec     Recorder
}

func NewActions(rec Recorder) *Actions {
	return &Actions{devices: make(map[string]*Device), rec: rec}
}

func (a *Actions) Register(zone string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if zone == "" {
		return fmt.Errorf("fire device zone must not be empty")
	}
	if _, ok := a.devices[zone]; ok {
		return nil
	}
	a.devices[zone] = &Device{Zone: zone, Powered: true}
	return nil
}

func (a *Actions) PowerOff(ctx context.Context, zone string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.devices[zone]
	if d == nil {
		return fmt.Errorf("fire device %s not registered", zone)
	}
	if d.Fault {
		return fmt.Errorf("fire device %s faulted", zone)
	}
	if !d.Powered {
		return nil
	}
	d.Powered = false
	if a.rec != nil {
		_ = a.rec.Append(ctx, "fire.poweroff", zone, zone)
	}
	return nil
}

func (a *Actions) PowerReset(ctx context.Context, zone string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.devices[zone]
	if d == nil {
		return fmt.Errorf("fire device %s not registered", zone)
	}
	if d.Fault {
		return fmt.Errorf("fire device %s faulted", zone)
	}
	if d.Powered {
		return nil
	}
	d.Powered = true
	if a.rec != nil {
		_ = a.rec.Append(ctx, "fire.reset", zone, zone)
	}
	return nil
}

func (a *Actions) SetFault(zone string, fault bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.devices[zone]
	if d == nil {
		return fmt.Errorf("fire device %s not registered", zone)
	}
	d.Fault = fault
	return nil
}

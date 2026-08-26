package alarm

import (
	"context"
	"fmt"

	"substationmonitor/internal/env"
)

type Dispatcher struct {
	mgr *Manager
}

func NewDispatcher(mgr *Manager) *Dispatcher {
	return &Dispatcher{mgr: mgr}
}

func (d *Dispatcher) Dispatch(ctx context.Context, e env.Env) error {
	if err := d.mgr.Evaluate(ctx, e); err != nil {
		return fmt.Errorf("dispatch evaluate: %w", err)
	}
	return nil
}

func (d *Dispatcher) Evaluate(ctx context.Context, e env.Env) error {
	return d.Dispatch(ctx, e)
}

func (d *Dispatcher) DispatchAll(ctx context.Context) error {
	zones := d.mgr.store.Zones()
	for _, e := range zones {
		if err := d.Dispatch(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

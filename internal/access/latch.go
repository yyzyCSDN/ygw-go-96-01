package access

import (
	"time"

	"substationmonitor/internal/env"
)

type Door struct {
	ID     string
	Zone   string
	State  env.DoorState
	Manual bool
	Since  time.Time
}

func (d *Door) IsOpen() bool {
	return d.State == env.DoorOpen
}

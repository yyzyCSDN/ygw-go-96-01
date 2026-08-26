package video

import (
	"context"
	"fmt"
)

func (l *Linkage) Command(ctx context.Context, zone, command string) (string, error) {
	l.mu.Lock()
	cam, ok := l.active[zone]
	if !ok {
		l.mu.Unlock()
		return "", fmt.Errorf("no active camera in zone %s", zone)
	}
	l.mu.Unlock()
	switch command {
	case "ptz-left", "ptz-right", "ptz-up", "ptz-down", "zoom-in", "zoom-out", "snapshot":
	default:
		return "", fmt.Errorf("unknown video command %q", command)
	}
	if l.rec != nil {
		_ = l.rec.Append(ctx, "video.command", zone, cam+" "+command)
	}
	return cam, nil
}

func (l *Linkage) LinkageCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, st := range l.states {
		if st == Tracking {
			count++
		}
	}
	return count
}

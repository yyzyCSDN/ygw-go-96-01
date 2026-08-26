package record

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/cespare/xxhash/v2"
)

type Entry struct {
	At          int64
	Kind        string
	Zone        string
	Detail      string
	Fingerprint string
}

type Recorder struct {
	dir  string
	path string
	mu   sync.Mutex
	open int
}

func NewRecorder(dir string) (*Recorder, error) {
	if dir == "" {
		return nil, fmt.Errorf("record directory must not be empty")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &Recorder{dir: dir, path: dir + string(os.PathSeparator) + "records.log"}, nil
}

func (r *Recorder) Append(ctx context.Context, kind, zone, detail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := Entry{
		At:          time.Now().UnixMilli(),
		Kind:        kind,
		Zone:        zone,
		Detail:      detail,
		Fingerprint: Fingerprint(kind, zone, detail),
	}
	handle, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	r.open++
	line := FormatEntry(e) + "\n"
	_, werr := handle.WriteString(line)
	cerr := handle.Close()
	r.open--
	if werr != nil {
		return werr
	}
	return cerr
}

func (r *Recorder) BeginCycle() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.open++
	return nil
}

func (r *Recorder) EndCycle() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.open > 0 {
		r.open--
	}
	return nil
}

func (r *Recorder) HandleCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.open
}

func Fingerprint(kind, zone, detail string) string {
	payload := fmt.Sprintf("%s|%s|%s", kind, zone, detail)
	return fmt.Sprintf("%016x", xxhash.Sum64String(payload))
}

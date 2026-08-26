package record

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (r *Recorder) Rotate() (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := os.Stat(r.path); os.IsNotExist(err) {
		return "", nil
	}
	target := filepath.Join(r.dir, "records-"+strconv.FormatInt(time.Now().UnixMilli(), 10)+".log")
	if err := os.Rename(r.path, target); err != nil {
		return "", err
	}
	return target, nil
}

func (r *Recorder) Archives() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "records-") && strings.HasSuffix(name, ".log") {
			out = append(out, filepath.Join(r.dir, name))
		}
	}
	sort.Strings(out)
	return out, nil
}

func (r *Recorder) TrimArchives(keep int) (int, error) {
	archives, err := r.Archives()
	if err != nil {
		return 0, err
	}
	removed := 0
	for i := 0; i < len(archives)-keep; i++ {
		if err := os.Remove(archives[i]); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

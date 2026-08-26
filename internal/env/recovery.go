package env

import "time"

func (s *Store) Recover(entries []Env) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range entries {
		if e.UpdatedAt.IsZero() {
			e.UpdatedAt = time.Now()
		}
		s.zones[e.Zone] = e
		s.live[e.Zone] = e
		s.seq[e.Zone] = e.Seq
	}
	return nil
}

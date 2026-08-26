package env

import "time"

func (s *Store) Recover(entries []Env) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range entries {
		if _, ok := s.live[e.Zone]; ok {
			continue
		}
		if e.UpdatedAt.IsZero() {
			e.UpdatedAt = time.Now()
		}
		s.zones[e.Zone] = e
		s.seq[e.Zone] = e.Seq
	}
	return nil
}

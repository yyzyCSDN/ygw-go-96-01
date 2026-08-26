package record

import "sort"

type KindStat struct {
	Kind  string
	Count int
}

type Stats struct {
	Total int
	Kinds []KindStat
}

func (r *Recorder) Stats() (Stats, error) {
	entries, err := r.ReadAll()
	if err != nil {
		return Stats{}, err
	}
	counts := make(map[string]int)
	for _, e := range entries {
		counts[e.Kind]++
	}
	var kinds []KindStat
	for kind, count := range counts {
		kinds = append(kinds, KindStat{Kind: kind, Count: count})
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i].Count > kinds[j].Count })
	return Stats{Total: len(entries), Kinds: kinds}, nil
}

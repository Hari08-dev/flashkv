package datastore

import (
	"encoding/json"
	"sort"
)

type ZSetEntry struct {
	Member string  `json:"member"`
	Score  float64 `json:"score"`
}

type ZSet struct {
	scores map[string]float64
	sorted []ZSetEntry
}

func NewZSet() *ZSet {
	return &ZSet{
		scores: make(map[string]float64),
		sorted: make([]ZSetEntry, 0),
	}
}

func (z *ZSet) less(a, b ZSetEntry) bool {
	if a.Score != b.Score {
		return a.Score < b.Score
	}
	return a.Member < b.Member
}

func (z *ZSet) search(entry ZSetEntry) int {
	return sort.Search(len(z.sorted), func(i int) bool {
		return !z.less(z.sorted[i], entry)
	})
}

// Add inserts a member with the given score or updates its score if it already exists.
// Returns true if a new member was added, false if an existing member was updated.
func (z *ZSet) Add(member string, score float64) bool {
	oldScore, exists := z.scores[member]
	if exists {
		if oldScore == score {
			return false
		}
		oldIdx := z.search(ZSetEntry{Member: member, Score: oldScore})
		if oldIdx < len(z.sorted) && z.sorted[oldIdx].Member == member {
			z.sorted = append(z.sorted[:oldIdx], z.sorted[oldIdx+1:]...)
		}
	}

	entry := ZSetEntry{Member: member, Score: score}
	idx := z.search(entry)
	z.sorted = append(z.sorted, ZSetEntry{})
	copy(z.sorted[idx+1:], z.sorted[idx:])
	z.sorted[idx] = entry
	z.scores[member] = score

	return !exists
}

// Remove deletes a member from the sorted set. Returns true if it existed.
func (z *ZSet) Remove(member string) bool {
	score, exists := z.scores[member]
	if !exists {
		return false
	}

	idx := z.search(ZSetEntry{Member: member, Score: score})
	if idx < len(z.sorted) && z.sorted[idx].Member == member {
		z.sorted = append(z.sorted[:idx], z.sorted[idx+1:]...)
	}
	delete(z.scores, member)
	return true
}

// Score returns the score of a member and whether it exists.
func (z *ZSet) Score(member string) (float64, bool) {
	score, ok := z.scores[member]
	return score, ok
}

// Range returns members in the inclusive rank range [start, stop].
// Negative indices count from the end (-1 is the last element).
func (z *ZSet) Range(start, stop int) []ZSetEntry {
	n := len(z.sorted)
	if n == 0 {
		return []ZSetEntry{}
	}

	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}

	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	if start > stop || start >= n {
		return []ZSetEntry{}
	}

	result := make([]ZSetEntry, stop-start+1)
	copy(result, z.sorted[start:stop+1])
	return result
}

func (z *ZSet) Len() int {
	return len(z.scores)
}

func (z *ZSet) MarshalJSON() ([]byte, error) {
	return json.Marshal(z.sorted)
}

func (z *ZSet) UnmarshalJSON(data []byte) error {
	var entries []ZSetEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	z.scores = make(map[string]float64, len(entries))
	z.sorted = make([]ZSetEntry, 0, len(entries))
	for _, e := range entries {
		z.Add(e.Member, e.Score)
	}
	return nil
}

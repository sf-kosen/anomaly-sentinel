package profile

import "sort"

func PruneTopK(counts map[string]int, k int) map[string]int {
	if len(counts) <= k {
		return counts
	}

	type pair struct {
		Key   string
		Count int
	}
	pairs := make([]pair, 0, len(counts))
	for key, count := range counts {
		pairs = append(pairs, pair{Key: key, Count: count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Count > pairs[j].Count
	})

	pruned := make(map[string]int, k)
	for i := 0; i < k && i < len(pairs); i++ {
		pruned[pairs[i].Key] = pairs[i].Count
	}
	return pruned
}

import (
	"slices"
	"maps"
	"cmp"
)

func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)

	for _, v := range nums {
		counts[v]++
	}

	sorted := sortMap(counts)
	return sorted[:k]
}

func sortMap(m map[int]int) []int {
	return slices.SortedFunc(maps.Keys(m), func(a, b int) int {
		return cmp.Compare(m[b], m[a])
	})
}
func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)

	for _, v := range nums {
		counts[v]++
	}

	result := make([]int, 0, k)
	for range k {
		hK := 0
		hV := -10001
		
		for key, value := range counts {
			if value > hV {
				hK = key
				hV = value
			}
		}

		delete(counts, hK)
		result = append(result, hK)
	}

	return result
}

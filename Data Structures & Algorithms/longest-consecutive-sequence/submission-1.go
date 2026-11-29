func longestConsecutive(nums []int) int {
	numSet := convertToSet(nums)

	// find number that potential of become beginning of the sequence
	seq := make(map[int]struct{})
	for _, v := range nums {
		if _, ok := numSet[v-1]; !ok {
			seq[v] = struct{}{}
		} 
	}

	// count the consecutive sequence of each beginnings
	longest := 0
	for k, _ := range seq {
		count := 1
		p := k + 1

		for true {
			if _, ok := numSet[p]; !ok {
				break
			}
			count++
			p++
		}

		if count > longest {
			longest = count
		}
	}

	return longest
}

func convertToSet(nums []int) map[int]struct{} {
	res := make(map[int]struct{})
	for _, v := range nums {
		res[v] = struct{}{}
	}

	return res
}
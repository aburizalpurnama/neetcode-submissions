func longestConsecutive(nums []int) int {
	set := convertToSet(nums)

	longest := 0
	for _, v := range nums {
		if _, ok := set[v-1]; !ok {
			tempLongest := 1
			pointer := v
			for true {
				if _, ok := set[pointer+1]; !ok {
					break
				}

				pointer++
				tempLongest++
			}

			if tempLongest > longest {
				longest = tempLongest
			}
		}
	}

	return longest
}

func convertToSet(nums []int) map[int]struct{} {
	set := make(map[int]struct{})
	for _, v := range nums {
		set[v] = struct{}{}
	}

	return set
}
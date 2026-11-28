func twoSum(nums []int, target int) []int {
	indexes := make(map[int]int)

	for i, v := range nums {
		if idx, ok := indexes[target - v]; ok && idx != i {
			return []int{idx, i}
		}

		indexes[v] = i
	}

	return nil
}

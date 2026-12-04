func twoSum(numbers []int, target int) []int {
	lookup := make(map[int]int)
	for i, v := range numbers {
		lookup[v] = i
	}

	res := make([]int, 2)
	for i, v := range numbers {
		x := target - v
		if j, ok := lookup[x]; ok && i != j {
			res[0] = i+1
			res[1] = j+1
			break
		}
	}

	return res
}

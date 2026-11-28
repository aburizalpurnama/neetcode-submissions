func twoSum(nums []int, target int) []int {
	im := make(map[int]int)
    for i, v := range nums {
		im[v] = i
	}

	for i, v := range nums {
		complement := target - v
		if vm, ok := im[complement]; ok && vm != i {
			return []int{i, vm}
		}
	}

	return nil
}

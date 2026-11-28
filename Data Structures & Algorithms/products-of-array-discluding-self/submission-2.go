func productExceptSelf(nums []int) []int {
	n := len(nums)
	pref := make([]int, len(nums))
	suff := make([]int, len(nums))
	result := make([]int, len(nums))

	pref[0] = 1
	suff[n - 1] = 1

	for i := 1; i <= n - 1; i++ {
		pref[i] = nums[i - 1] * pref[i - 1]
	}

	for i := n - 2; i >= 0; i-- {
		suff[i] = nums[i + 1] * suff[i + 1]
	}

	for i, _ := range nums {
		result[i] = pref[i] * suff[i]
	}

	return result
}
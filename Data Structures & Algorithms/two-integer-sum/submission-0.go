func twoSum(nums []int, target int) []int {
    pLeft := 0
	pRight := pLeft + 1

	for pLeft < len(nums) {
		for pRight < len(nums) {
			if nums[pLeft] + nums[pRight] == target {
				return []int{pLeft, pRight}
			}
			pRight++
		}

		pLeft++
		pRight = pLeft + 1
	}

	return []int{pLeft, pRight}
}

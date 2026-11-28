func hasDuplicate(nums []int) bool {
    hm := make(map[int]bool)
	for _, v := range nums {
		if _, ok := hm[v]; ok {
			return true
		}
		hm[v] = true
	}

	return false
}

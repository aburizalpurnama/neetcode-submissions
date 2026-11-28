func productExceptSelf(nums []int) []int {
	n := len(nums)
	prefs := make([]int, n)
	suffs := make([]int, n)
	res := make([]int, n)

	prefs[0] = 1 // prefix dari index ke-0 selalu 1 karena ini yang paling kiri
	suffs[n-1] = 1 // suffix dari index ke n-1 selalu 1 karena ini yang paling kanan

	// collect he prefixes
	for i := 1; i <= n-1; i++ {
		prefs[i] = nums[i - 1] * prefs[i - 1]
	}

	res[n-1] = prefs[n-1] // karena kita sudah dapat value prefix dari semua index, maka kita bisa dapatkan result dari index ke n-1 yaitu prefs[n-1]

	// collect suffs sekaligus hitung result di index tsb
	for i := n-2; i >= 0; i-- {
		suffs[i] = nums[i + 1] * suffs[i + 1]
		res[i] = prefs[i] * suffs[i]
	}

	return res
}

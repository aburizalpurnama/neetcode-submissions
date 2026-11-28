func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sMap := make(map[rune]int, len(s))

	for _, r := range s {
		if _, ok := sMap[r]; ok {
			sMap[r]++
			continue
		}

		sMap[r] = 1
	}

	for _, r := range t {
		if _, ok := sMap[r]; !ok {
			return false
		}

		sMap[r]--
	}

	for _, v := range sMap {
		if v != 0 {
			return false
		}
	}

	return true
}

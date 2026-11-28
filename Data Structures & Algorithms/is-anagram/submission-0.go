func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sMap := make(map[rune]int)
	tMap := make(map[rune]int)

	for _, r := range s {
		if _, ok := sMap[r]; ok {
			sMap[r]++
			continue
		}

		sMap[r] = 1
	}

	for _, r := range t {
		if _, ok := tMap[r]; ok {
			tMap[r]++
			continue
		}

		tMap[r] = 1
	}

	for k, v := range sMap {
		if tMap[k] != v {
			return false
		}
	}

	return true
}

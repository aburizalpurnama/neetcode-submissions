func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	sMap := map[rune]int{}
	tMap := map[rune]int{}
	for i, c := range s {
		sMap[c]++
		tMap[rune(t[i])]++
	}
	for k, v := range sMap {
		if v != tMap[k] {
			return false
		}
	}
	return true
}

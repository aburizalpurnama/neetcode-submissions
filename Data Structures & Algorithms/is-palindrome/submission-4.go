func isPalindrome(s string) bool {
	runes := toTruncatedRunes(s)
	n := len(runes)

	for i := 0; i <= (n / 2) - 1; i++ {
		if runes[i] != runes[n - 1 - i] {
			return false
		}
	}

	return true
}

func toTruncatedRunes(s string) []rune {
	runes := []rune(s)
	res := make([]rune, 0, len(s))

	for _, v := range runes {
		if v >= 'A' && v <= 'Z' {
			res = append(res, []rune(strings.ToLower(string(v)))[0])
		} else if (v >= 'a' && v <= 'z') || (v >= '0' && v <= '9') {
			res = append(res, v) 
		}
	}

	return res
}
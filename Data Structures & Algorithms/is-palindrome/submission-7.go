func isPalindrome(s string) bool {
	runes := []rune(s)

	leftP := 0
	rightP := len(runes) - 1
	for leftP < rightP {
		if !isAlpNum(runes[leftP]) {
			leftP++
			continue
		}

		if !isAlpNum(runes[rightP]) {
			rightP--
			continue
		}

		if normalize(runes[leftP]) != normalize(runes[rightP]) {
			return false
		}

		leftP++
		rightP--
	}

	return true
}

func isAlpNum(r rune) bool {
	if r >= 'a' && r <= 'z' {
		return true
	} 

	if r >= 'A' && r <= 'Z' {
		return true
	}

	if r >= '0' && r <= '9' {
		return true
	}

	return false
}

func normalize(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return []rune(strings.ToLower(string(r)))[0]
	}

	return r
}
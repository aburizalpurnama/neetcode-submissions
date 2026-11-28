func groupAnagrams(strs []string) [][]string {
	result := [][]string{}
	subArr := make(map[string][]string)

	for _, str := range strs {
		if _, ok := subArr[sortRune(str)]; ok{
			subArr[sortRune(str)] = append(subArr[sortRune(str)], str)
			continue
		}

		subArr[sortRune(str)] = []string{str}
		// for j, str2 := range strs {
		// 	if i != j && check(str, str2) {

		// 	}
		// }
	}

	for _, v := range subArr {
		result = append(result, v)
	}	

	return result
}

func check(str1, str2 string) bool {
	if len(str1) != len(str2) {
		return false
	}

	str1Count := make(map[rune]int)
	str2Count := make(map[rune]int)
	for i, r := range str1 {
		str1Count[r]++
		str2Count[rune(str2[i])]++
	}

	for k, v := range str1Count {
		if v != str2Count[k]{
			return false
		}
	}


	return true
}

func sortRune(str string) string {
	runes := []rune(str)
	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})

	return string(runes)
}
const separator string = "\br"

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	return fmt.Sprintf("=%s", strings.Join(strs, separator))
}

func (s *Solution) Decode(encoded string) []string {
	if encoded == "" {
		return []string{}
	}

	if encoded == "=" {
		return []string{""}
	}

	return strings.Split(string([]rune(encoded)[1:]), separator)
}

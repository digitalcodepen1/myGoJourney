package piscine

func Rot14(s string) string {
		var result strings.builder
	for _, c := range s {
		if 'a' <= c && c <= 'z' {
			result.WriteRune('a' + (c-'a'+14)%26)
		} else if 'A' <= c && c <= 'Z' {
			result.WriteRune('A' + (c-'A'+14)%26)
		} else {
			result.WriteRune(c)
		}
	}
	return result.string()
}

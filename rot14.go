package piscine

import "strings"

func Rot14(s string) string {
	var result strings.Builder
	for _, r := range s {
		if 'a' <= r && r <= 'z' {
			result.WriteRune('a' + (r-'a'+14)%26)
		} else if 'A' <= r && r <= 'Z' {
			result.WriteRune('A' + (r-'A'+14)%26)
		} else {
			result.WriteRune(r)
		}
	}
	return result.string()
}

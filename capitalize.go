package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	isNewWord := true

	for i, r := range runes {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if isNewWord {
				if r >= 'a' && r <= 'z' {
					runes[i] = r - 32
				}
				isNewWord = false
			} else {
				if r >= 'A' && r <= 'Z' {
					runes[i] = r + 32
				}
			}
		} else {
			isNewWord = true
		}
	}
	return string(runes)
}

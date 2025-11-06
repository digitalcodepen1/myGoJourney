package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}

	result := ""
	for a := 2; a < len(str); a += 3 {
		result += string(str[a])
	}

	return result + "\n"
}

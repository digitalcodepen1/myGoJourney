package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	totalLen := 0
	for _, s := range args {
		totalLen += len(s)
	}
	totalLen += len(args) - 1

	result := make([]byte, totalLen)

	pos := 0
	for i, s := range args {
		copy(result[pos:], s)
		pos += len(s)

		if i < len(args)-1 {
			result[pos] = '\n'
			pos++
		}
	}

	return string(result)
}

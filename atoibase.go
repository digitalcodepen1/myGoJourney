package piscine

func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for _, r := range s {
		index := indexInBase(r, base)
		if index == -1 {
			return 0
		}
		result = result*baseLen + index
	}
	return result
}

func indexInBase(r rune, base string) int {
	for i, br := range base {
		if br == r {
			return i
		}
	}
	return -1
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i, r1 := range base {
		if r1 == '+' || r1 == '-' {
			return false
		}
		for j, r2 := range base {
			if i != j && r1 == r2 {
				return false
			}
		}
	}
	return true
}

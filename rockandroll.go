package piscine

func RockAndRoll(w int) string {
	if w < 0 {
		return "error: number is negative\n"
	}

	if (w%2 == 0) && (w%3 == 0) {
		return "rock and roll\n"
	}
	if w%2 == 0 {
		return "rock\n"
	}
	if w%3 == 0 {
		return "roll\n"
	}

	return "error: non divisible\n"
}

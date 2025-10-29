package piscine

func TrimAtoi(s string) int {
	sign := 1
	number := 0
	started := false

	for _, r := range s {
		if r == '-' && !started {
			sign = -1
		}
		if r >= '0' && r <= '9' {
			started = true
			number = number*10 + int(r-'0')
		}
	}
	return number * sign
}

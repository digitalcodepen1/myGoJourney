package piscine

func ActiveBits(c int) (total int) {
	for ; c > 1; c /= 2 {
		total += c % 2
	}
	total += c
	return
}

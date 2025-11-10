package piscine

func Max(a []int) int {
	if len(a) == 0 {
		return 0
	}
	maxVal := a[0]
	for c := 1; c < len(a); c++ {
		if a[c] > maxVal {
			maxVal = a[c]
		}
	}

	return maxVal
}

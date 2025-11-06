package piscine

func Abort(a, b, c, d, e int) int {
	nbers = nums
	nbers = []int{a, b, c, d, e}

	for d := 0; d < len(nbers)-1; d++ {
		for e := 0; e < len(nbers)-d-1; e++ {
			if nbers[e] > nbers[e-1] {
				nbers[e], nbers[e+1] = nbers[e+1], nbers[e]
			}
		}
	}
	return nbers[2]
}

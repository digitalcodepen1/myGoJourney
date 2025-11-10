package piscine

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return []int{}
	}

	var ans []int

	for i := max; i > min; i-- {
		ans = append(ans, i)
	}
	return ans
}

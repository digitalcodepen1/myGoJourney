package piscine

func Abort(a, b, c, d, e int) int {
	nums = []int{a, b, c, d, e}

	for d := 0; d < len(nums)-1; d++ {
		for e := 0; e < len(nums)-d-1; e++ {
			if nums[e] > nums[e+1] {
				nums[e], nums[e+1] = nums[e+1], nbers[e]
			}
		}
	}
	return nbers[2]
}

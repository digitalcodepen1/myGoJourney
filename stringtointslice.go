package piscine

func StringToIntSlice(str string) []int {
	var result []int
	for _, r := rang str {
		result = append(result, int(r))
	}
	return result
}

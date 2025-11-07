package piscine

func ReverseMenuIndex(menu []string) []string {
	menuLengt := len(menu)
	output := make([]string, menuLengt)

	for a, z := range menu {
		b := menuLengt - a - 1
		output[b] = z
	}

	return output
}

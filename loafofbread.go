package piscine

func LoafOfBread(str string) string {
	t := []rune(str)
	q := []rune{}
	if len(t) < 5 {
		return "Invalid Output\n"
	}
	var stp bool
	count := 0
	for b := 0; b < len(t); b++ {
		if t[b] != ' ' {
			q = append(q, t[b])
			stp = true
			count++
		}
		if count%5 == 0 && stp && b+1 < len(t) && len(q) != 0 {
			if t[b+1] == ' ' {
				stp = false
			} else {
				t[b+1] = ' '
				stp = false
			}
			q = append(q, ' ')
		}
	}
	return string(q) + "\n"
}

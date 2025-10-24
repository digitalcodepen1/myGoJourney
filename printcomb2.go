package printcomb2go

import "github.com/01-edu/z01"

func main() {
	Piscine.PrintComb2()
	for c := 0; c <= 98; c++ {
		for d := c + 1; d <= 99; d++ {
			z01.PrintRune(rune('0' + c/10))
			z01.PrintRune(rune('0' + c%10))
			z01.PrintRune(' ')
			z01.PrintRune(rune('0' + d/10))
			z01.PrintRune(rune('0' + d%10))
			if c != 98 || d != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}

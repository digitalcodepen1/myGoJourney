package piscinego

import "github.com/01-edu/z01"

func PrintComb() {
	for c := '0'; c <= '7'; c++ {
		for d := c + 1; d <= '8'; d++ {
			for e := d + 1; e <= '9'; e++ {
				z01.PrintRune(c)
				z01.PrintRune(d)
				z01.PrintRune(e)

				// Don't print comma and space after the last combination (789)
				if c != '7' || d != '8' || e != '9' {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
	z01.PrintRune('\n')
}

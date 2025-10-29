package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		n := int64(nbr) * -1
		printNbrBasePositive64(n, base)
	} else {
		printNbrBasePositive(int64(nbr), base)
	}
}

func printNbrBasePositive64(n int64, base string) {
	baseLen := int64(len(base))
	if n >= baseLen {
		printNbrBasePositive64(n/baseLen, base)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

func printNbrBasePositive(n int64, base string) {
	printNbrBasePositive64(n, base)
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i, r1 := range base {
		if r1 == '+' || r1 == '-' {
			return false
		}
		for j, r2 := range base {
			if i != j && r1 == r2 {
				return false
			}
		}
	}
	return true
}

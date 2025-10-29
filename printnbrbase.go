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
		printNegative(nbr, base)
	} else {
		printPositive(nbr, base)
	}
}

func printNegative(n int, base string) {
	baseLen := len(base)
	if n/baseLen != 0 {
		printNegative(n/baseLen, base)
	}
	index := -(n % baseLen)
	z01.PrintRune(rune(base[index]))
}

func printPositive(n int, base string) {
	baseLen := len(base)
	if n/baseLen != 0 {
		printPositive(n/baseLen, base)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

// Checks if base is valid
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

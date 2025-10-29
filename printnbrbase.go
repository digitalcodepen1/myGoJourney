package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)
	if baseLen < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -2147483648 {
			printNbrBasePositive(-(nbr / baseLen), base)
			z01.PrintRune(rune(base[-(nbr % baseLen)]))
			return
		}
		nbr = -nbr
	}

	printNbrBasePositive(nbr, base)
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

// --- Recursive helper function to print number ---
func printNbrBasePositive(n int, base string) {
	baseLen := len(base)
	if n >= baseLen {
		printNbrBasePositive(n/baseLen, base)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

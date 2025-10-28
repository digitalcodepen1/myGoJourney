package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int

	var solve func(int)
	solve = func(col int) {
		if col == 8 {
			for i := 0; i < 8; i++ {
				z01.PrintRune(rune(board[i] + '0'))
			}
			z01.PrintRune(rune(10)) // '\n' but written as rune(10) (allowed)
			return
		}
		for row := 1; row <= 8; row++ {
			valid := true
			for prev := 0; prev < col; prev++ {
				if board[prev] == row ||
					board[prev]-row == prev-col ||
					row-board[prev] == prev-col {
					valid = false
					break
				}
			}
			if valid {
				board[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}

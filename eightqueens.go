package piscine

import "fmt"

func EightQueens() {
	var board [8]int
	solve(board, 0)
}

func solve(board [8]int, col int) {
	if col == 8 {
		for i := 0; i < 8; i++ {
			fmt.Print(board[i])
		}
		fmt.Println()
		return
	}

	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func isSafe(board [8]int, col int, row int) bool {
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := board[prevCol]

		// Same row
		if prevRow == row {
			return false
		}

		// Same diagonal
		if abs(prevRow-row) == abs(prevCol-col) {
			return false
		}
	}
	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

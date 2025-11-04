package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	msg := []rune{'x', ' ', '=', ' '}
	for _, r := range msg {
		z01.PrintRune(r)
	}

	// print 42 without using digit literals
	d0 := '0'
	z01.PrintRune(d0 + 4)
	z01.PrintRune(d0 + 2)

	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	z01.PrintRune(d0 + 2)
	z01.PrintRune(d0 + 1)
	z01.PrintRune('\n')
}

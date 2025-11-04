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

	d0 := '0'

	for _, r := range []rune{'x', ' ', '=', ' '} {
		z01.PrintRune(r)
	}

	z01.PrintRune(d0 + 4)
	z01.PrintRune(d0 + 2)

	for _, r := range []rune{',', ' ', 'y', ' ', '=', ' '} {
		z01.PrintRune(r)
	}

	z01.PrintRune(d0 + 2)
	z01.PrintRune(d0 + 1)

	z01.PrintRune('\n')
}

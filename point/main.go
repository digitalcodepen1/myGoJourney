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

func printNumber(n int) {
	d0 := '0'
	z01.PrintRune(d0 + rune(n/10))
	z01.PrintRune(d0 + rune(n%10))
}

func main() {
	points := &point{}
	setPoint(points)

	for _, r := range []rune{'x', ' ', '=', ' '} {
		z01.PrintRune(r)
	}
	printNumber(points.x)

	for _, r := range []rune{',', ' ', 'y', ' ', '=', ' '} {
		z01.PrintRune(r)
	}
	printNumber(points.y)

	z01.PrintRune('\n')
}

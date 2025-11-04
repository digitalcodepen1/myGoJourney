package main

import "github.com/01-edu/z01"

type point struct {
	x rune

	y rune
}

func update(p *point) {

	one := 'b' - 'a'

	two := 'c' - 'a'

	four := 'e' - 'a'

	ten := 'k' - 'a'

	p.x = four*ten + two

	p.y = two*ten + one

}

func showStr(s string) {

	for _, r := range s {

		z01.PrintRune(r)

	}

}

func showNum(n rune) {

	if n == 0 {

		z01.PrintRune('0')

		return

	}

	if n < 0 {

		z01.PrintRune('-')

		n = -n

	}

	var buf [20]rune

	i := 0

	for n > 0 {

		buf[i] = n % 10

		n /= 10

		i++

	}

	for j := i - 1; j >= 0; j-- {

		z01.PrintRune('0' + buf[j])

	}

}

func main() {

	points := &point{}

	update(points)

	showStr("x = ")

	showNum(points.x)

	showStr(", y = ")

	showNum(points.y)

	showStr("\n")

}

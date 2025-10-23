package main

import "github.com/01-edu/z01"

func main() {
	for d := 'z'; d >= 'a'; d-- {
		z01.PrintRune(d)
	}
	z01.PrintRune('\n')
}

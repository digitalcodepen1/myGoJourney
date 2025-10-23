package main

import "github.com/01-edu/z01"

func main() {
	for d := 'a'; d >= 'z'; d-- {
		z01.PrintRune(d)
	}
	z01.PrintRune('\n')
}

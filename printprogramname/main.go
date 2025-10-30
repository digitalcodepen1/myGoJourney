package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programName := os.Args[0]

	lastSlash := -1
	for i, r := range programName {
		if r == '/' {
			lastSlash = i
		}
	}

	for _, r := range programName[lastSlash+1:] {
		z01.PrintRune(r)
	}

	z01.PrintRune('\n')
}

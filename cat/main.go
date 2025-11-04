package main

import (
	"bufio"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			printLine(scanner.Text())
		}
		return
	}

	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printError("ERROR: open " + filename + ": no such file or directory\n")
			os.Exit(1)
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			printLine(scanner.Text())
		}

		file.Close()
	}
}

func printLine(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func printError(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

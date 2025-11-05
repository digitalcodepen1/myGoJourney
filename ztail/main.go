package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s -c N file...\n", os.Args[0])
		return
	}

	if os.Args[1] != "-c" {
		fmt.Fprintf(os.Stderr, "Error: only -c option is supported\n")
		return
	}

	var n int
	_, err := fmt.Sscanf(os.Args[2], "%d", &n)
	if err != nil || n < 0 {
		fmt.Fprintf(os.Stderr, "Error: invalid byte count\n")
		return
	}

	files := os.Args[3:]
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no input files\n")
		return
	}

	multiple := len(files) > 1
	exitCode := 0

	for i, file := range files {
		if multiple {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", file)
		}

		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: %v\n", file, err)
			exitCode = 1
			continue
		}

		if n < len(data) {
			data = data[len(data)-n:]
		}
		fmt.Print(string(data))
	}

	if exitCode != 0 {
		panic(exitCode)
	}
}

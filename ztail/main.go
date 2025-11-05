package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s -c N file...\n", os.Args[0])
		os.Exit(1)
	}

	if os.Args[1] != "-c" {
		fmt.Fprintf(os.Stderr, "Error: only -c option is supported\n")
		os.Exit(1)
	}

	var n int
	_, err := fmt.Sscanf(os.Args[2], "%d", &n)
	if err != nil || n < 0 {
		fmt.Fprintf(os.Stderr, "Error: invalid byte count\n")
		os.Exit(1)
	}

	files := os.Args[3:]
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no input files\n")
		os.Exit(1)
	}

	exitCode := 0
	multiple := len(files) > 1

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

	os.Exit(exitCode)
}

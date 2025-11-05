package main

import (
	"fmt"
	"os"
)

func printTailFromBytes(data []byte, n int) {
	if n >= len(data) {
		fmt.Printf("%s", string(data))
	} else {
		fmt.Printf("%s", string(data[len(data)-n:]))
	}
}

func main() {
	if len(os.Args) < 4 || os.Args[1] != "-c" {
		return
	}

	count := 0
	for _, r := range os.Args[2] {
		count = count*10 + int(r-'0')
	}

	files := os.Args[3:]
	multi := len(files) > 1
	errorFound := false
	somethingPrinted := false

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Println(err)
			errorFound = true
			somethingPrinted = true
			continue
		}

		if multi {
			if somethingPrinted {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", file)
		}

		printTailFromBytes(data, count)
		somethingPrinted = true
	}

	if errorFound {
		os.Exit(1)
	}
}

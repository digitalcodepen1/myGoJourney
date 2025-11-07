package main

import (
	"fmt"
	"os"
)

func main() {
	for _, i := range os.Args[1:] {
		if i == "01" || i == "galaxy" || i == "galaxy 01" {
			fmt.Println("Alert!!!")
			return
		}
	}
}

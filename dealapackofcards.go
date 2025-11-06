package piscine

import "fmt"

func DealAPackOfCard(deck []int) {
	for a := 0; a < 4; a++ {
		fmt.Printf("Player %d: ", a+1)
		for b := 0; b < 3; b++ {
			card := deck[a*3+b]
			if b < 2 {
				fmt.Printf("%d, ", card)
			} else {
				fmt.Printf("%d", card)
			}
		}
		fmt.Printf("\n")
	}
}

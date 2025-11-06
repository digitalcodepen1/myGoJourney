package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var t food
	if order == "burger" {
		t.preptime = 15
	} else if order == "chips" {
		t.preptime = 10
	} else if order == "nuggets" {
		t.preptime = 12
	} else {
		return 404
	}
	return t.preptime
}

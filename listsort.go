package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}

	head := l
	swapped := true

	for swapped {
		swapped = false
		current := head

		for current.Next != nil {
			next := current.Next

			if current.Data > next.Data {
				current.Data, next.Data = next.Data, current.Data
				swapped = true
			}
			current = current.Next
		}
	}

	return head
}

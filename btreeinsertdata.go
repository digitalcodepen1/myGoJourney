package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}

	current := root
	for {
		if data < current.Data {
			if current.Left == nil {
				current.Left = &TreeNode{Data: data, Parent: current}
				return current.Left
			}
			current = current.Left
		} else {
			if current.Right == nil {
				current.Right = &TreeNode{Data: data, Parent: current}
				return current.Right
			}
			current = current.Right
		}
	}
}

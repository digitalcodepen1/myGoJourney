package piscine

type TreeNode struct {
	Left   *TreeNode
	Data   string
	Right  *TreeNode
	Parent *TreeNode
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}

	current := root
	var parent *TreeNode

	for current != nil {
		parent = current
		if data < current.Data {
			current = current.Left
		} else if data > current.Data {
			current = current.Right
		} else {
			current = current.Right
		}
	}

	newNode := &TreeNode{Data: data, Parent: parent}

	if data < parent.Data {
		parent.Left = newNode
	} else {
		parent.Right = newNode
	}

	return root
}

func BTreeIsBinary(root *TreeNode) bool {
	var isBinaryUtil func(node *TreeNode, min *string, max *string) bool

	isBinaryUtil = func(node *TreeNode, min *string, max *string) bool {
		if node == nil {
			return true
		}

		if max != nil && node.Data >= *max {
			return false
		}

		if min != nil && node.Data <= *min {
			return false
		}

		if !isBinaryUtil(node.Left, min, &node.Data) {
			return false
		}

		if !isBinaryUtil(node.Right, &node.Data, max) {
			return false
		}

		return true
	}

	return isBinaryUtil(root, nil, nil)
}

package piscine

type TreeNode struct {
	Left  *TreeNode
	Data  string
	Right *TreeNode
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

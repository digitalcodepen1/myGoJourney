package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBinaryHelper(root, nil, nil)
}

func isBinaryHelper(node, min, max *TreeNode) bool {
	if node == nil {
		return true
	}

	if (min != nil && node.Data <= min.Data) || (max != nil && node.Data >= max.Data) {
		return false
	}

	return isBinaryHelper(node.Left, min, node) && isBinaryHelper(node.Right, node, max)
}

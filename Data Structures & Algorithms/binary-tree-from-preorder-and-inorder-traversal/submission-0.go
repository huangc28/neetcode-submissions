/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
/*

preorder traversal: root left right
inorder traversal: left root right

In each recursion, the 1st element is always the root node. Then,
we can partition left and right nodes from inorder traversal by 
identify the location of root node in the inorder array. 
*/
func buildTree(preorder []int, inorder []int) *TreeNode {
	node := &TreeNode{}
	node.Val = preorder[0]

	rootIdx := findRootIndex(node.Val, inorder)
	leftInorder := inorder[:rootIdx]
	rightInorder := inorder[rootIdx+1:]

	if len(leftInorder) == 0 {
		node.Left = nil
	} else {
		node.Left = buildTree(preorder[1:1+len(leftInorder)], leftInorder)
	}

	if len(rightInorder) == 0 {
		node.Right = nil
	} else {
		node.Right = buildTree(preorder[1+len(leftInorder):], rightInorder)
	}

	return node
}

// Find the index of root in inorder array.
func findRootIndex(val int, inorder []int) int {
	targetIdx := 0
	for idx := range inorder {
		if val == inorder[idx] {
			targetIdx = idx
			break
		}
	}
	return targetIdx
}
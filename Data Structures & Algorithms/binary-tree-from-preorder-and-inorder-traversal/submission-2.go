/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	node := &TreeNode{Val: preorder[0]}	
	
	preOrderIdx := findInOrderIdx(node.Val, inorder)
	leftInOrder := inorder[:preOrderIdx]
	rightInOrder := inorder[preOrderIdx+1:]

	if len(leftInOrder) == 0 {
		node.Left = nil
	} else {
		node.Left = buildTree(preorder[1:1+len(leftInOrder)], leftInOrder)
	}

	if len(rightInOrder) == 0 {
		node.Right = nil
	} else {
		node.Right = buildTree(preorder[1+len(leftInOrder):], rightInOrder)
	}

	return node
}

func findInOrderIdx(val int, inorder []int) int {
	targetIdx := 0	
	for idx := range inorder {
		if inorder[idx] == val {
			targetIdx = idx
			break
		}
	}
	return targetIdx
} 

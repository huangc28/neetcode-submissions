/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
/*
1 < 2 < 3 ---> true

	   2 --> true
	  /  \
	 1    3
	/ \  /  \
   t   t t   t

(left == nil || left.Val < root.Val ) && (right == nil || right.Val > root.Val) && 
	leftIsBst && 
	rightIsBst

left is bst, right is bst, root is not bst since 2 > 1 < 3
	   1 
	  /  \
	 2    3
	/ \   / \
   t.  t t.  t

   (min, max)
	   5
	  /  \
 (min, 5) (5,Max)
	 4.    6 
	/ \   / \
  nil nil 3  7  (6,Int32Max)
         (5,6)

      (min, max)
		 1
		/ \
 (min, 1)
	   2   3
*/
func isValidBST(root *TreeNode) bool {
	return validBst(root, math.MinInt, math.MaxInt) 
}

func validBst(root *TreeNode, min, max int) bool {
	if root == nil {
		return true
	}

	// Check if the root value is within the range of min & max
	if root.Val <= min || root.Val >= max {
		return false	
	}

	// Check the left subtree, max should be the current root value
	// Check the right substree, min should be the current root value
	return validBst(root.Left, min, root.Val) && validBst(root.Right, root.Val, max)
}

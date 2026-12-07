/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

/*. 
	    (k=1)
	      4
	    /   \
	  (k=2)  (0)
	   3      5
	  /      /  \
	(k=3)
    2
   / \
  t   t
*/
func kthSmallest(root *TreeNode, k int) int {
	res := 0
	var dfs func(root *TreeNode)
	dfs = func(root *TreeNode) {
		if root == nil {
			return
		}

		// Check left node
		dfs(root.Left)
		k -= 1
		if k == 0 { // we found kth smallest 
			res = root.Val
			return
		}
		dfs(root.Right)
	}

	dfs(root)

	return res
}

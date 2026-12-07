/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

/*
	   1
	  / \
     (2) (3)
	 2    3

- what's the max path sum of 2
  max(0, 0, 2) = 2

- what's the max path sum of 3
  max(0, 0, 3)

- what's the max path sum of 1?
  - can be 2, left subtree
  - can be 3, right subtree
  - can be 1 + 2 + 3, left + right + root
  - can be 1 root

post order traversal, for each recursion, we check 
  - maxLeftOrRight = max(leftMaxSum, rightMaxSum)
  - if maxLeftOrRight is negative, ignore it 

   -3
   / \

*/
func maxPathSum(root *TreeNode) int {
  maxPathSum := math.MinInt
  var postOrder func(root *TreeNode) int
  postOrder = func(root *TreeNode) int {
    if root == nil {
      return 0
    }

    leftPathSum := postOrder(root.Left)
    rightPathSum := postOrder(root.Right)
    // We don't need to consider adding the path sum if 
    // either path sum is less than 0.
    maxLeftOrRight := max(max(leftPathSum, rightPathSum), 0)

    currPathSum := max(root.Val + maxLeftOrRight, root.Val + leftPathSum + rightPathSum)
    maxPathSum = max(currPathSum, maxPathSum)

    return root.Val + maxLeftOrRight
  }

  postOrder(root)
  return maxPathSum
}

func max(i, j int) int {
  if i > j {
    return i
  }
  return j
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
/*
   1 --> 1
  /  \
 2.   3  --> 2
     /
    4 --> 3
*/
func maxDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }

    leftD := countDepth(root.Left, 1)
    rightD := countDepth(root.Right, 1)

    return max(leftD, rightD)
}

func countDepth(root *TreeNode, currDepth int) int {
    if root == nil {
        return currDepth
    }
    currDepth += 1
    leftD := countDepth(root.Left, currDepth)
    rightD := countDepth(root.Right, currDepth)

    return max(leftD, rightD)
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

/* 
    1. meet root node, check left subtree, check right subtree
    2. if a root node is 0, it must be balanced, and it's height is 0, return 0 since it has no height
    3. if a root node is not 0, we need to check if it's balanced by checking
      - left node is balanced
      - right node is balanced
      - abs(left subtree height - right subtree height) < 2
    4. return true to parent recursive func and the max height of the current node max(leftHeight, rightHeight)
*/
func isBalanced(root *TreeNode) bool {
    var calcBalanced func(root *TreeNode) (bool, int)
     calcBalanced = func(root *TreeNode) (bool, int) {
        // If it's a nil node, it has no height, return 0
        if root == nil {
            return true, 0
        }

        // If it's not a nil node, perform checks
        leftBalanced, leftHeight := calcBalanced(root.Left)
        rightBalanced, rightHeight := calcBalanced(root.Right)

        // Not balanced , return false
        if !leftBalanced || !rightBalanced || absDiff(leftHeight, rightHeight) > 1 {
            return false, 0
        }

        return true, max(leftHeight, rightHeight)+1
     }

     balanced, _ := calcBalanced(root)
     return balanced
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

func absDiff(i, j int) int {
    if i > j {
        return i - j
    }
    return j - i
}

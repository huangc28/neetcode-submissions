/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
/*
goodNodes=[2,3,5]
     Int32Min
        2
       /  \
     (2)  (2) 2>1, not good
     1.    1
    /.    /. \
  (2).   (2). (2) 2<=5 good
  3       1.   5
        2>1, not good

We can use stack (depth first search) or recursive approach to solve this problem

stack=[~(2,Int32Min),~(1,2),~(1,2),~(5,2),(3,2)]
res=3
*/
func goodNodes(root *TreeNode) int {
    res := 0
    var dfs func(root *TreeNode, currMax int) 

    dfs = func(root *TreeNode, currMax int) {
        if root == nil {
            return
        }

        // Check if current node value >= currMax, it's a good node.
        if root.Val >= currMax {
            res += 1
        }

        // dfs the left node node 
        dfs(root.Left, max(root.Val, currMax))

        // dfs the right node
        dfs(root.Right, max(root.Val, currMax))
    }

    dfs(root, math.MinInt32)
    
    return res
}
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

 /*
 1. check left subtree to find it's diameter, if it's nil, return 0
 2. check right subtree to find it's diameter, if it's nil, return 0
 3. max(left subtree, right subtree, right + left subtree), 

max=0,3

  (0,3)
    1
   / \ 
  n   2
    (2,1)
     /  \ 
    3    4 
  (1,0) (0,0)
   /.   
  5 
 (0,0)

 */

func diameterOfBinaryTree(root *TreeNode) int {
    maxD := 0
    var countDiameter func(root *TreeNode) int
    countDiameter = func(root *TreeNode) int {
        if root == nil {
            return 0
        }

        leftMaxD := countDiameter(root.Left)
        rightMaxD := countDiameter(root.Right)
        maxLeftOrRight := max(leftMaxD, rightMaxD)
        currMaxD := max(maxLeftOrRight, leftMaxD + rightMaxD)
        maxD = max(currMaxD, maxD)
        
        return maxLeftOrRight+1
    }

    countDiameter(root)

    return maxD
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
    sol := make([][]int, 0)
    if root == nil {
        return sol
    }
    q := make([]*TreeNode, 0)
    q = append(q, root)

    for len(q) > 0 {
        lq, ls := make([]*TreeNode, 0), make([]int, 0)
        for len(q) > 0 {
            node := q[0]
            q = q[1:]
            ls = append(ls, node.Val)

            if node.Left != nil {
                lq = append(lq, node.Left)
            }
            if node.Right != nil {
                lq = append(lq, node.Right)
            }
        }
        q = lq
        sol = append(sol, ls)
    }

    return sol
}

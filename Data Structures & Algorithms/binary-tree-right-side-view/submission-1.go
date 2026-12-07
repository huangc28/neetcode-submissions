/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
/*
we can do level order traversal, which is breadth first search.

q = [~1,~2,~3,~4,~5,~6,~7]
res = [1,3,7]
*/
func rightSideView(root *TreeNode) []int {
    q := make([]*TreeNode, 0)
    res := make([]int, 0)

    if root == nil {
        return res
    }

    // Append the first level node to q
    q = append(q, root)
    for len(q) > 0 {
        lres := q[len(q)-1]
        res = append(res, lres.Val) // Append the right most node to res
        lq := make([]*TreeNode, 0)
        for len(q) > 0 {
            node := q[0]
            q = q[1:]

            if node.Left != nil {
                lq = append(lq, node.Left)
            }

            if node.Right != nil {
                lq = append(lq, node.Right)
            }
        }

        q = lq
    }

    return res
}

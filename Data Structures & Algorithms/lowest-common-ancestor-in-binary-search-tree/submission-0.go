/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

/*
1. If we found a split (p < root && q > root) during the traversal of BST, that node will be the common ancestor
2. If p < root && q < root, traverse to the left node
3. If p > root && q > root, traverse to the right node

p = 7, q = 9

        5
      /   \
     3      8 --> a
    / \    /  \  
   1   4  7    9
    \
     2
*/
func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
    if (p.Val < root.Val && q.Val > root.Val) || p.Val > root.Val && q.Val < root.Val {
        return root
    } 

    if root.Val == p.Val || root.Val == q.Val {
        return root
    }

    if p.Val > root.Val && q.Val > root.Val {
        return lowestCommonAncestor(root.Right, p, q)
    } 

    return lowestCommonAncestor(root.Left, p, q)
}

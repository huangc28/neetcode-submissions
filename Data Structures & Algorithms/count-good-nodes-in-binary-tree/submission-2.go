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
type StackNode struct {
    Node *TreeNode
    MaxVal int
}

func goodNodes(root *TreeNode) int {
    stack := make([]*StackNode, 0)
    res := 0
    stack = append(stack, &StackNode{ Node: root, MaxVal: math.MinInt32 })

    for len(stack) > 0 {
        node := stack[len(stack)-1]
        stack = stack[:len(stack)-1]

        if node.Node.Val >= node.MaxVal {
            res += 1
        }

        if node.Node.Right != nil {
            stack = append(
                stack, 
                &StackNode{ 
                    Node: node.Node.Right, 
                    MaxVal: max(node.Node.Val, node.MaxVal) ,
                })
        }

        if node.Node.Left != nil {
            stack = append(
                stack, 
                &StackNode{ 
                    Node: node.Node.Left, 
                    MaxVal: max(node.Node.Val, node.MaxVal) ,
                })
        }
    }

    return res
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}
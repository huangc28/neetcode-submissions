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
  2   3
     / \
	4   5

dfs
stack=[~1,~3,~2,~n,~n,~5,~4,n,n]
s="12nn34nn5nn"
          i

	  1
	 / \ 
   2    3  
  / \  / \
 n   n 4  5

*/
type Codec struct {
    
}

func Constructor() Codec {
	return Codec{}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	stack := make([]*TreeNode, 0)
	s := ""
	
	stack = append(stack, root)
	for len(stack) > 0 {
		// Pop the node out of the stack	
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		
		// Construct string. Append val at the rear of the string
		if node == nil {
			s += "N,"
			continue
		} else {
			s += fmt.Sprintf("%d,", node.Val)
		}
		
		// Push right / left node 
		stack = append(stack, node.Right)
		stack = append(stack, node.Left)
	}

	return strings.TrimRight(s, ",")
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	idx := 0
	digArr := strings.Split(data, ",")
	var dfs func() *TreeNode
	dfs = func() *TreeNode {
		if digArr[idx] == "N" || idx >= len(digArr) {
			idx += 1
			return nil
		}

		// Construct root node 
		dig, _ := strconv.Atoi(digArr[idx])
		root := &TreeNode{ Val: dig }
		idx += 1

		// Construct left / right tree 
		root.Left = dfs()
		root.Right = dfs()
		return root
	}

	var root *TreeNode
	root = dfs()

	return root
}

/*
Monotonic Stack, 代表 height in stack 是 increasing order.
為什麼要用 Monotonic stack?
1. 左邊的 height 比右邊的矮, 代表左邊的方塊可以往右邊延伸
2. 左邊的 height 比右邊的高, 左邊方塊不能往右邊延伸. 這種情況	
	- 計算完左邊方塊的 area width = i-histogram position * height, compare the max area
	- pop 左邊方塊 from stack
	- 要是左邊的方塊的 height > current 方塊的 height, continue above steps
	- 要是左邊方塊 height <= current 方塊的 height, 這個方塊還可以往右邊延伸, stop iteration
3. stack 剩下的方塊都可以往右延伸的終點, 計算剩下方塊的 area and compare the max



heights=[7,1,7,2,2,4]
stack=[(idx,height)]


*/
func largestRectangleArea(heights []int) int {
	// (index, height)
	stack := make([][2]int, 0, len(heights))
	maxarea := 0
	
	for i := 0; i < len(heights); i++ {
		// 要是 stack 不為空並且左邊的 height 比右邊的高, 那我們開始	
		// 計算 top of the stack rectangle(左邊)可以延伸到右邊的 area
		// heights[i] < stack[len(stack)-1][1]
		//   i-stack[len(stack)-1][0] * stack[len(stack)-1][1]
		startIdx := i
		for len(stack) > 0 && stack[len(stack)-1][1] > heights[i] {
			top := stack[len(stack)-1]
			width, height := i - top[0], top[1]
			area := width * height
			if area > maxarea {
				maxarea = area
			}
			startIdx = top[0]
			// pop 這個 rectangle 因為他不能繼續延伸到右邊了
			stack = stack[:len(stack)-1]
		}
		
		// Push current rectangle to stack 
		stack = append(stack, [2]int{startIdx, heights[i]})
	}

	// 現在 stack 裡面剩下的 rectangle 都可以延伸到最右邊. 計算剩餘的 area of rectangles that can be extended to the rightmost
	for i := len(stack)-1; i >= 0; i-- {
		width := len(heights) - stack[i][0]
		height := stack[i][1]
		area := width * height	
		if area > maxarea {
			maxarea = area
		}
	}

	return maxarea
}

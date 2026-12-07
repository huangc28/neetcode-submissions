/*
[(0,2),(1,1),(2,5),(3,6),(4,2),(5,3)]
                                 i
max area = ~0,~2,~6,10
stack = [(0,1),(2,2),(5,3)]
                 j       
i=0, stack is empty, push to stack
i=1, `0` can't extend to right anymore, calc the area and pop
i=2, `1` can extend to right (1<5), push to stack
i=3, `2` can extend to right (5,6), push to stack
i=4, `3` can't extend to right (6>2), calc the area and pop
i=5, `4` can extend to right, push to stack

(6-5)*3 = 3
(6-2)*2 = 8
(6-0)*1 = 6

*/
func largestRectangleArea(heights []int) int {
    // Store slice of (index, height)
    stack := make([][]int, 0, len(heights))
    maxArea := 0

    for i := 0; i < len(heights); i++ {
        // If current height >= stack[len(stack)-1][1], the top rectangle in the stack can extend further, push to stack.
        if len(stack) == 0 || heights[i] >= stack[len(stack)-1][1] {
            stack = append(stack, []int{i, heights[i]})
            continue
        }

        // If current current height < stack[len(stack)-1][1], the top rectangle in the stack can't  extend further
        // calculate the area and compare with the max area
        currRect := []int{i, heights[i]}
        for len(stack) > 0 && heights[i] < stack[len(stack)-1][1] {
            // calc the most recent area
            prevRect := stack[len(stack)-1]
            w, h := i - prevRect[0], prevRect[1]
            area := w * h
            maxArea = max(maxArea, area)

            // pop the most recent rectangle out from the stack 
            stack = stack[:len(stack)-1]

            // set the starting index of current rect to the one that popped
            currRect[0] = prevRect[0]
        }
        
        stack = append(stack, currRect)
    }

    for j := len(stack)-1; j >= 0; j-- {
        w, h := len(heights) - stack[j][0], stack[j][1]
        area := w * h
        maxArea = max(maxArea, area)
    }

    return maxArea
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

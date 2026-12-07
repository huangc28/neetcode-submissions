// height = [1,7,2,5,4,7,3,6]
// hieght = [2,2,2]
            //    l r
func maxArea(heights []int) int {
    maxarea := 0    
    l, r := 0, len(heights)-1
    for l < r {
        // calculate the area enclosed by 2 pointers
        currarea := (r-l) * min(heights[l], heights[r]) // 4, 2
        maxarea = max(maxarea, currarea) // 4

        // Move whichever height that is shorter between l & r 
        if heights[l] < heights[r] {
            l++
        } else if heights[l] > heights[r] {
            r--
        } else {
            l++
        }
    }

    return maxarea
}

func min(i, j int) int {
    if i < j {
        return i
    }
    return j
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}
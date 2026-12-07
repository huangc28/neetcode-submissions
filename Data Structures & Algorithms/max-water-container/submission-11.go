// height = [1,7,2,5,4,7,3,6]
// hieght = [2,2,2]
            //    l r
func maxArea(heights []int) int {
    maxa := 0
    l, r := 0, len(heights)-1
    for l < r {
        curra := (r-l) * min(heights[l], heights[r])
        maxa = max(maxa, curra)

        if heights[l] < heights[r] || heights[l] == heights[r] {
            l++
        } else {
            r--
        }
    }
    return maxa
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
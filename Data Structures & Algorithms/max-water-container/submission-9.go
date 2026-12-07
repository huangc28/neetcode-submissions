// height = [1,7,2,5,4,7,3,6]
// hieght = [2,2,2]
            //    l r
func maxArea(heights []int) int {
    maxa := 0
    for i := 0; i < len(heights); i++ {
        for j := i+1; j < len(heights); j++ {
            curra := (j-i) * min(heights[i], heights[j])
            maxa = max(maxa, curra)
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
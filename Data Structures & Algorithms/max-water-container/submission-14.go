/*
max=36
[1,7,2,5,4,7,3,6]
     i     j

- (1)*(7-0)=7
- (6)*(7-1)=36
- (3)*(6-1)=15
- (7)*(5-1)=28
- (7)*(5-1)=28
- (2)*(5-2)=6
*/
func maxArea(heights []int) int {
	i, j := 0, len(heights)-1	
	maxarea := math.MinInt
	for i < j {
		width := j - i
		height := min(heights[i], heights[j])
		area := width * height

		if area > maxarea {
			maxarea = area
		} 

		if heights[i] < heights[j] {
			i++
		} else {
			j--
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

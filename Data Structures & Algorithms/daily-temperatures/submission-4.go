/*
[30,38,30,36,35,40,28]
                 i
 
stack=[38]
res=[1,4,1,2,1,0,0]
*/
func dailyTemperatures(temperatures []int) []int {
	stack := make([]int, 0, len(temperatures))
	res := make([]int, len(temperatures))
	
	for i, tmp := range temperatures {
		for len(stack) > 0 && tmp > temperatures[stack[len(stack)-1]] {
			diff := i - stack[len(stack)-1]
			res[stack[len(stack)-1]] = diff
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, i)
	}

	return res
}

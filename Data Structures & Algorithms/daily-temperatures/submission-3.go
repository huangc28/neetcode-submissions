/*
 0  1  2  3  4  5  6
[30,38,30,36,35,40,28]
                    i                         
	          
stack=[~0,~1,~2,~3,~4,6] 
res=[1,4,1,2,1,0,0]

Initialize res to store how long does it take until a warmer day and stack to store day that haven't found the answer yet
如果 current temperature 比 stack 頭一個 temperature 還溫暖就把它 pop 出來. 計算 current day - 那一天的距離 assign 到 res.

*/
func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len((temperatures)))	
	stack := make([]int, 0, len(temperatures))

	for i, t := range temperatures {
		for len(stack) > 0 && t > temperatures[stack[len(stack)-1]] {
			prevDayIdx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			res[prevDayIdx] = i - prevDayIdx
		}
		stack = append(stack, i)
	}

	return res
}

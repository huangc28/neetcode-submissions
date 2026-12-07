// [30,38,30,36,35,40,28] 
// stack
func dailyTemperatures(temperatures []int) []int {
    ans := make([]int, len(temperatures))
    stack := make([]int, 0, len(temperatures))

    for i, temp := range temperatures {
        for len(stack) > 0 && temp > temperatures[stack[len(stack)-1]] {
            day := stack[len(stack)-1]
            ans[day] = i - day
            stack = stack[:len(stack)-1]
        }
        stack = append(stack, i)
    }

    return ans
}

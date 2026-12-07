/*
res = []
q = [6]

1 2 1 0 4 2 6 
i
*/
func maxSlidingWindow(nums []int, k int) []int {
    q := make([]int, 0)
    res := make([]int, 0)
    
    for i := 0; i < len(nums); i++ {
        for len(q) > 0  && q[len(q)-1] < nums[i] {
            q = q[:len(q)-1] // pop the last 
        }

        q = append(q, nums[i])
        if i >= k && q[0] == nums[i-k] {
            q = q[1:]
        }

        if i >= k-1 {
            res = append(res, q[0])        
        } 
    }

    return res
}

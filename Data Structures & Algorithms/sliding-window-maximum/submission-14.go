/*
k=3
deq=[4] -> store index
res=[2,2,4]
[1,2,1,0,4,2,6]
       l
           r

*/
func maxSlidingWindow(nums []int, k int) []int {
	deq := make([]int, 0, k) // store index
	res := make([]int, 0, len(nums))
	l := 0
	for r := 0; r < len(nums); r++ {
		// front of deq should be largest number index
		for len(deq) != 0 && nums[r] >= nums[deq[len(deq)-1]] {
			deq = deq[:len(deq)-1] // pop the last element
		}
		deq = append(deq, r)

		if r-l+1 < k {
			continue
		}

		res = append(res, nums[deq[0]])
		if deq[0] == l {
			deq = deq[1:]
		}
		l++
	}
	return res
}

/*
nums=[1,2,4,6]
- left of 1 has no digit, so the prod is 1 
- left of 2 is 1 so 1 * 1 = 1 
- left of 4 is 2 so 2 * 1 = 2 
- left of 6 is 4 so 4 * 2 = 2 

leftprod = [1,1,2,8]

- right of 1 has no digit, so the prod is 1
- right of 4 is 6, so the prod is 1 * 6 = 6
- right of 2 is 4, so the prod is 4 * 6 = 24
- right of 1 is 2, so the prod is 2 * 24 = 48

rightprod = [48,24,6,1]

*/
func productExceptSelf(nums []int) []int {
	leftprod := 1
	lefts := make([]int, len(nums))
	lefts[0] = leftprod
	for i := 1; i < len(lefts); i++ {
		// calc the leftprod at current position
		leftprod *= nums[i-1]
		lefts[i] = leftprod
	}

	rightprod := 1
	rights := make([]int, len(nums))
	rights[len(nums)-1] = rightprod
	for i := len(rights)-2; i >= 0; i-- {
		rightprod *= nums[i+1]	
		rights[i] = rightprod
	}

	// calc prod at each pos
	for i := 0; i < len(lefts); i++ {
		lefts[i] = lefts[i] * rights[i]
	}

	return lefts
}

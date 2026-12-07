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

  
Optimize: 

nums=[1,2,4,6]
            i
ans=[1,1,2,8]
                 
leftprod=8
for 
	ans[3]=leftprod
	leftprod *= nums[3]

rightprod=1
nums=[1,2,4,6]
ans =[1,24,12,6]
        i
for 
	ans[2] = ans[2] * 6
	rightprod *= nums[2]
	

*/
func productExceptSelf(nums []int) []int {
	res := make([]int, len(nums))	

	leftprod := 1
	for i := 0; i < len(nums); i++ {
		res[i] = leftprod
		leftprod *= nums[i] // calc left product for the next position
	}

	rightprod := 1
	for i := len(nums) - 1; i >= 0; i-- {
		res[i] = res[i] * rightprod
		rightprod *= nums[i]
	}

	return res
}

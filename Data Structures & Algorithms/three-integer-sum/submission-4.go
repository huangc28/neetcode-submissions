/*
target=0
[-1,0,1,2,-1,-4]
[-4,-1,-1,0,1,2]
          i
            j k  
-4+-1+2=-3,-3<0,j++
-4-1+2=-3,-3<0,j++
-4+0+2=2,2>0,k--
*/
func threeSum(nums []int) [][]int {
	res := make([][]int, 0)
	if len(nums) == 0 {
		return res
	}
	sort.Ints(nums)
	for i := 0; i < len(nums)-2; i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		j, k := i+1, len(nums)-1
		for j < k {
			sum := nums[i] + nums[j] + nums[k]
			if sum == 0 { // we found a solution
				res = append(res, []int{nums[i], nums[j], nums[k]})
				j++	
				k--

				for j < k && nums[j] == nums[j-1] {
					j++
				}
				for j < k && nums[k] == nums[k+1] {
					k--
				}
			} else if sum < 0 {
				j++
			} else {
				k--
			}
		}
	}
	return res
}

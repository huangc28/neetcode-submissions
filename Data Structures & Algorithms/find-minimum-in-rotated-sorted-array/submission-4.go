/*
min=~max,~5,1
[3,4,5,6,1,2]
           r
         m
	   l    
(5+0)/2=2


*/
func findMin(nums []int) int {
	l, r := 0, len(nums)-1	
	
	for l < r {
		mid := (l+r)/2
		// 當 nums[mid] > nums[r], 最小值在右邊
		if nums[mid] > nums[r] {
			l = mid+1
		} 
		if nums[mid] < nums[r] {
			r = mid
		}
	}
	return nums[l]
}

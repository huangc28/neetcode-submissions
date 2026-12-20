/*
nums = [1,2,3,4,5,6]
先觀察, 要是 array 往右邊 rotate 3 次:
[4,5,6,1,2,3]
          
       l    
          
	   m
我們會有兩個 ascending order 的 section
- 4,5,6
- 1,2,3

要是 nums[m] > nums[r], 代表 6 比右邊所有數字都大, 那最小數字就在右邊
要是 nums[m] <= nums[r], 代表 最小數字在左 section 包含 nums[r]
*/
func findMin(nums []int) int {
	l, r := 0, len(nums)-1	
	for l < r {
		mid := (l+r)/2
		if nums[mid] > nums[r] { // min is at the right side
			l = mid+1		
		} else {
			r = mid
		}
	}
	return nums[l]
}

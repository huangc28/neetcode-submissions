/*
[3,4,5,6,1,2] target = 1
 l         r
     m  
[2,3,4,5,6,1]
           r
           l
           m
[2,3,4,5,6,1]

(0+5)/2=2, 左半部是有序的, 右半部是無序的. 怎麼判斷? 4 > 2

[4,5,6,7,0,1,2] target=0
         l   r
           m
[3,1] targert=1
   r
   l
   m
*/
func search(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := (l+r)/2
		if nums[mid] == target {
			return mid
		}
		
		// Determine if left portion is in ascending order
		if nums[mid] >= nums[l] {
			if target >= nums[l] && target < nums[mid] { // target 在左邊有序的部分
				r = mid - 1	
			} else {
				l = mid + 1
			}	
		} else { // 如果左半邊無序, 代表右半邊一定有序
			if target > nums[mid] && target <= nums[r] {
				l = mid + 1
			} else {
				r = mid - 1
			}
		}
	}	
	return -1
}

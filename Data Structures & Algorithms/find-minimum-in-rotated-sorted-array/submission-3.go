// nums = [3,4,5,6,1,2]
//               r l  
//                  
// - nums[m] > nums[l], nums[m] is part of the left sequence, hence, search right
// - nums[m] is not greater than nums[l], nums[m] isn't part of the left sequence, search left, 
// - since r < l, break the loop
func findMin(nums []int) int {
    l, r := 0, len(nums)-1
    minVal := math.MaxInt64
    for l <= r {
        // If the array is already sorted
        if nums[l] < nums[r] {
            minVal = min(minVal, nums[l])
            break
        }

        m := (l+r)/2
        minVal = min(minVal, nums[m])
        // is nums[m] >= nums[l] ? If it does, then midVal is part of the left sequence, search right
        if nums[m] >= nums[l] {
            l = m + 1
        } else {
            r = m - 1
        }
    }
    return minVal
}

func min(i, j int) int {
    if i < j {
        return i
    }
    return j
}
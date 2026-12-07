func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    a, b := nums1, nums2
    total := len(a) + len(b) // number of elements, not indecies
    half := (total+1) / 2

    if len(b) < len(a) { // Make a shorter
        a, b = b, a
    }

    l, r := 0, len(a) // Again, number of elements, not indecies
    for l <= r {
        leftPartNum := (l+r)/2 // Left partition contains number of elements 
        rightPartNum := half-leftPartNum // Right partition contains number of elements

        aLeft := math.MinInt64 // So we can compare
        if leftPartNum > 0 {
            aLeft = a[leftPartNum-1]
        } 
        aRight := math.MaxInt64
        if leftPartNum < len(a) {
            aRight = a[leftPartNum]
        }
        bLeft := math.MinInt64
        if rightPartNum > 0 {
            bLeft = b[rightPartNum-1]
        }
        bRight := math.MaxInt64 
        if rightPartNum < len(b) {
            bRight = b[rightPartNum]
        }

        if aLeft <= bRight && bLeft <= aRight {
            if total%2 != 0 { // odd
                return float64(max(aLeft, bLeft))
            } 
            return (float64(max(aLeft, bLeft)) + float64(min(aRight, bRight))) / 2.0
        }

        if aLeft > bRight {
            r = leftPartNum - 1
        } else {
            l = leftPartNum + 1
        }
    }
    
    return -1
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

func min(i , j int) int {
    if i < j {
        return i
    }
    return j
}

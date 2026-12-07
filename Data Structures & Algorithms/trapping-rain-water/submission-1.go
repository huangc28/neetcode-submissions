func trap(height []int) int {
    l, r := 0, len(height)-1
    maxLeft, maxRight := height[l], height[r]
    maxArea := 0
    for l < r {
        if maxLeft <= maxRight {
            l++
            canTrap := maxLeft - height[l]
            if canTrap > 0 {
                maxArea += canTrap
            }
            maxLeft = max(maxLeft, height[l])
        } else {
            r--
            canTrap := 1 * maxRight - height[r]
            if canTrap > 0 {
                maxArea += canTrap
            }
            maxRight = max(maxRight, height[r])
        } 
    }
    return maxArea
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

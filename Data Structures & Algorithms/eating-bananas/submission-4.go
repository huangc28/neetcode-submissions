func minEatingSpeed(piles []int, h int) int {
    // Find the max speed koko has to eat
    largest := -1
    for _, pile := range piles {
        largest = max(largest, pile)
    }

    minSpeed, maxSpeed := 1, largest
    res := largest
    
    for minSpeed <= maxSpeed {
        midSpeed := (minSpeed + maxSpeed)/2
        if canFinish(midSpeed, h, piles) { // Eat slower to find if eating slower can also finish the piles
            res = midSpeed
            maxSpeed = midSpeed-1
        } else { // Eat faster
            minSpeed = midSpeed+1
        }
    }
    return res
}

func canFinish(midSpeed, h int, piles []int) bool {
    // Calculate the total time to finish eating the piles when eating at midSpeed / hour
    total := 0
    for _, pile := range piles {
        a := float64(pile) / float64(midSpeed) // calc decimal points
        b := math.Ceil(a) // round up decimal
        total += int(b)
    }
    return total <= h
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}
/*
[1,4,3,2], h=9
   4
一次吃四跟一定可以在時間內吃完
[1,2,3,4]
 i     j
   m 
 
Find the largest pile in piles. Use binary search 
*/
func minEatingSpeed(piles []int, h int) int {
	most := 0	
	for i := 0; i < len(piles); i++ {
		most = max(most, piles[i])	
	}
	
	i, j := 1, most
	res := most
	for i <= j {
		speed := (i+j)/2
		if canFinish(piles, speed, h) { // Try eating slower
			res = min(res, speed)
			j = speed - 1	
		} else { // Try eating faster
			i = speed + 1
		}
	}

	return res
}

func canFinish(piles []int, speed, h int) bool {
	hours := 0
	for _, pile := range piles {
		ph := pile / speed 
		if pile % speed != 0 {
			ph++
		}
		hours += ph
		if hours > h {
			return false
		}
	}

	return true	
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}

func min(i, j int) int {
	if i < j {
		return i
	}
	return j
}

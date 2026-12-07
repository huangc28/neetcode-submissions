/*
[0,2,0,3,1,0,1,3,2,1]
                   i
leftmax
i=1, min(0,3)-0=0 can't trap
i=1, min(0,3)-2=-2, can't trap
i=2, min(2,3)-0=2, can trap 2
i=3, min(2,3)-3=-1, can't trap
i=4, min(3,3)-1=2, trap 2
i=5, min(3,3)-0=3, trap 3
i=6, min(3,3)-1=2, trap 2
i=7, min(3,2)-3=-1, can't trap
i=8, min(3,1)-2=-1, can't trap
i=9, min(3,0)-1=-1, can't trap

0 -> can not contain any water
2 -> 
*/
func trap(height []int) int {
	maxlefts := make([]int, len(height))
	maxleft := 0
	for i := 0; i < len(height); i++ {
		maxlefts[i] = maxleft
		maxleft = max(height[i], maxleft)
	}

	maxrights := make([]int, len(height))
	maxright := 0
	for i := len(height)-1; i >= 0; i-- {
		maxrights[i] = maxright
		maxright = max(height[i], maxright)
	}

	res := 0
	for i := 0; i < len(height); i++ {
		amount := min(maxlefts[i], maxrights[i]) - height[i]
		if amount > 0 {
			res += amount
		}
	}
	return res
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

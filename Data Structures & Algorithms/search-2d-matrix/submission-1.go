/*
1. Identify which row the target lies. target >= matrix[y][0] && target <= matrix[y][len(matrix[y])-1]
2. once we've identify which row the target lies, we can perform regular binary search on that row
*/
func searchMatrix(matrix [][]int, target int) bool {
	u, b := 0, len(matrix)-1 // Try to find which row the target lies
	tr := math.MaxInt
	for u <= b {
		mid := (u+b)/2	
		if target >= matrix[mid][0] && target <= matrix[mid][len(matrix[mid])-1] {
			tr = mid	
			break
		} else if target < matrix[mid][0] {
			b = mid - 1
		} else {
			u = mid + 1
		}
	}
	
	if tr == math.MaxInt {
		return false
	}
	
	// Perform binary search on target row
	i , j := 0, len(matrix[tr])-1
	for i <= j {
		mid := (i+j)/2
		if matrix[tr][mid] == target {
			return true
		} else if matrix[tr][mid] > target {
			j = mid-1			
		} else {
			i = mid+1
		}
	}	
	return false
}

func searchMatrix(matrix [][]int, target int) bool {
    // We first need to identify which row the target is possibly in.
    t, b := 0, len(matrix)-1
    targetRow := -1
    for t <= b {
        mid := (t+b)/2    
        if matrix[mid][0] <= target && target <= matrix[mid][len(matrix[0])-1] {
            targetRow = mid
            break
        }

        if target < matrix[mid][0] {
            b = mid-1
        } else {
            t = mid+1
        }
    }

    if targetRow == -1 {
        return false
    }

    l, r := 0, len(matrix[targetRow])-1
    for l <= r {
        mid := (l+r)/2
        if matrix[targetRow][mid] == target {
            return true
        }

        if matrix[targetRow][mid] > target {
            r = mid-1
        } else {
            l = mid+1
        }
    }

    return false
}
func maxSlidingWindow(nums []int, k int) []int {
    if len(nums) == 0 || k == 0 {
        return nil
    }

    // 優化 1: 預先分配好解答所需的精準容量，避免 append 時重新分配記憶體
    maxnums := make([]int, 0, len(nums)-k+1)
    
    // 維持原樣: 使用 len(nums) 確保 q = q[1:] 時不會越界或觸發擴容
    q := make([]int, 0, len(nums)) 
    // l := 0

    for r := 0; r < len(nums); r++ {
        // 1. 維持單調遞減隊列：把比當前數字小的都 pop 掉
        for len(q) > 0 && nums[r] >= nums[q[len(q)-1]] {
            q = q[:len(q)-1]    
        }
        q = append(q, r)
        
        // 2. 移除視窗外的過期元素
        // 優化 2: 因為 l 每次只加 1，最多只有一個過期，用 if 即可
        if q[0] < r-k+1 {
            q = q[1:]
        }

        // 3. 視窗達到 k 時，開始記錄最大值並滑動左邊界
        if r >= k - 1 {
            maxnums = append(maxnums, nums[q[0]])
        }
    }

    return maxnums
}
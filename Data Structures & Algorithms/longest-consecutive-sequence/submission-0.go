func longestConsecutive(nums []int) int {
    numMap := make(map[int]bool)

    for _, num := range nums {
        numMap[num] = true
    }

    maxLen := 0
    for num := range numMap {
        if numMap[num-1] {
            continue
        }

        currLen := 1
        for numMap[num+currLen] {
            currLen += 1
        }

        if currLen > maxLen {
            maxLen = currLen
        }
    }

    return maxLen
}

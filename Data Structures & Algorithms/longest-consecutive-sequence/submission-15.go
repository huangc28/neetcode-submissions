/*
nums=[2,20,4,10,3,4,5]

直覺會是, 先 sort, [2, 3, 4, 5, 10, 20]. 然後 iterate through the sorted array
				        i
1. longest = 1
2. sorted[1] = sorted[1-1]+1, longest = 2
3. sorted[2] = sorted[2-1]+1, longest = 3
4. sorted[3] = sorted[3-1]+1, longest = 4
5. sorted[4] ~= sorted[4-1]+1, longest = 4
6. sorted[5] ~= sorted[5-1]+1, longest = 4


*/
func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	set := make(map[int]bool)	
	for _, num := range nums {
		set[num] = true
	}

	longest := 1
	for _, num := range nums {
		// Check if num is the start of a sequence
		if _, exists := set[num-1]; exists {
			continue	
		}

		streak := 1
		for set[num+streak] {
			streak++
		}

		if streak > longest {
			longest = streak
		}
	}

	return longest
}

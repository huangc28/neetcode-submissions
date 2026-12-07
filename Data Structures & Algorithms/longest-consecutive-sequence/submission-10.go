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
	sort.Ints(nums)

	longest := 1
	currmax := 1
	for i := 1; i < len(nums); i++ {
		if nums[i] == nums[i-1]+1 {
			currmax++
		} else if nums[i] == nums[i-1] {
			
		} else {
			currmax = 1
		}

		if currmax > longest {
			longest = currmax
		}	
	}

	return longest
}

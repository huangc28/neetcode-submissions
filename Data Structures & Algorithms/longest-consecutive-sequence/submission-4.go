func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	nummap := make(map[int]bool)
	for _, num := range nums {
		nummap[num] = true
	}

	longest := 1
	for _, num := range nums {
		if nummap[num-1] {
			continue
		}

		seqlen := 1
		for nummap[num+seqlen] {
			seqlen += 1
		}

		if seqlen > longest {
			longest = seqlen
		}
	}
	
	return longest
}
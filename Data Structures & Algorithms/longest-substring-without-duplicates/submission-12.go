func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]bool)
	l, r := 0, 0
	maxsub := 0
	
	for  r < len(s) {
		// Until s[r] is not seen, shrink window by move l forward
		for seen[s[r]] {
			delete(seen, s[l])	
			l++
		}

		seen[s[r]] = true
		maxsub = max(maxsub, r-l+1)
		r++
	}
	return maxsub
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}
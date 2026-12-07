/*
zxyzxyz
    l
       r

maxLen := 3

seen = {
	z: true
	x: true
	y: true
}
*/
func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]bool)
	l, r := 0, 0	
	maxLen := 0

	for r < len(s) {
		for seen[s[r]] {
			seen[s[l]] = false
			l += 1
		}	

		seen[s[r]] = true
		maxLen = max(maxLen, r-l+1)
		r += 1
	}

	return maxLen
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}
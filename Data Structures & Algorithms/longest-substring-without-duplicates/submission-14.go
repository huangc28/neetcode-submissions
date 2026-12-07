/*
s = zxyzxyz
        l
	      r

maxLen=3
{
	z: true
	x: true
	y: true
}
*/
func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]bool)
	maxLen := 0
	l := 0
	for r := 0; r < len(s); r++ {
		// If we've seen the char
		// shrink window by moving l forward
		for l < r && seen[s[r]] {
			delete(seen, s[l])
			l++
		}

		seen[s[r]] = true
		maxLen = max(maxLen, r-l+1)
	}

	return maxLen
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}

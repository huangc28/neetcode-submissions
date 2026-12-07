/*
zxyzxyz
i
j 

{
 a:0
 b:0
 c:0
 ...
 x:1
 y:1
 z:2
}


*/
func lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	seen := make(map[byte]bool)
	longest := math.MinInt
	l := 0
	for r := 0; r < len(s); r++ {
		for l < r && seen[s[r]] { // If we've seen the char, move `l` forward.
			seen[s[l]] = false
			l++
		}

		seen[s[r]] = true
		longest = max(longest, r-l+1)
	}
	return longest
}

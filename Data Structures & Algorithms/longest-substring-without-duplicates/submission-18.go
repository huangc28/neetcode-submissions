/*
zxyzxyz
l
   r

longest: ~min,~1,2 
seen: {z:3,x:1,y:2}

- z 出現過, 上次出現 z 的 index 是 0, 把 l 移動到上次出現過的 pos + 1. update `z` pos to 1
- x 出現過, 上次出現 x 的 index 是 1, 把 l 移動到上次出現過 x pos + 1. update `x` pos to 2
*/
func lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	seen := make(map[byte]int)
	l, longest := 0, 0
	for r := 0; r < len(s); r++ {
		// If we've seen this char before, move `l` to the last seen pos + 1
		if idx, exists := seen[s[r]]; exists { 
			if idx >= l {
				l = idx+1
			} 
		}
		seen[s[r]] = r
		longest = max(longest, r-l+1)
	}
	return longest
}

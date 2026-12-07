/*
s = OUZODYXAZV
          l
	          r
t = XYZ

minStr = YXAZ

sCnt = {
	Z: 1
	Y: 0
	X: 1
}

tCnts = {
	X: 1
	Y: 1
	Z: 1
}


- Count t string chars using [26]int{}
- Use window slide
- If s[r] exist in tCnts, add sCnts, check tCnts == sCnts, if they are the same that means we found a substring `t`
  in `t`. Start strinking window `l` pointer to right until `tCnts` and `sCnts` 
  aren't the same. Each Successful shrink, we update the min string if substring
  formed by `r` and `l` are shorter than the current min string
- If tCnts != sCnts, continue expand the substring until 
  1. reaches the end of `s`
  2. we found tCnts == sCnts

*/
func minWindow(s string, t string) string {
	if len(t) > len(s) {
		return ""
	} 
	tCnts, sCnts := make(map[byte]int), make(map[byte]int)
	
	// Count char of `t`
	for i := 0; i < len(t); i++ {
		tCnts[t[i]]++ 
	}

	l :=  0
	minLen := math.MaxInt
	minStr := ""
	for r := 0; r < len(s); r++ {
		// Add s[r - 'A'] to sCnts, if s[r - 'A']
		// exists in tCnts.
		if _, exists := tCnts[s[r]]; exists {
			sCnts[s[r]]++
		}

		// We found every char in `t` in `s` substring formed by `l` and `r`.
		// Start shrinking `l` 
		for validSubstring(sCnts, tCnts) {
			if len(s[l:r+1]) < minLen {
				minStr = s[l:r+1]	
				minLen = len(s[l:r+1])
			}

			// If s[l] exists in tCnts, 
			// we deduct sCnts[s[l] - 'A'] by 1
			if _, exists := tCnts[s[l]]; exists {
				sCnts[s[l]]--
			}
			l += 1
		}
	} 	

	if minLen == math.MaxInt {
		return ""	
	}

	return minStr
}

func validSubstring(sCnts, tCnts map[byte]int) bool {
	// If char count s[t[i]-'']
	for char, cnt := range tCnts {
		if sCnts[char] < cnt {
			return false
		}		
	}
	return true
}
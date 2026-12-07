/*
s = OUZODYXAZV  
          l
	          r
t = XYZ

has = 2
need = 3
str = YXAZ

sCnts 
{
	Z: 1
	Y: 0
	X: 1
}

tCnts 
{
	X: 1
	Y: 1
	Z: 1
}

*/
func minWindow(s string, t string) string {
	if len(s) < len(t) {
		return ""
	}

	sCnts := make(map[byte]int)
	tCnts := make(map[byte]int)

	// Count char in t 
	for i := 0; i < len(t); i++ {
		tCnts[t[i]]++
	}
	
	minLen := math.MaxInt64
	minStr := ""
	has := 0
	need := len(tCnts)
	l := 0

	for r := 0; r < len(s); r++ {
		// Increment `sCnts` if s[r] exists in t[r]
		if _, exists := tCnts[s[r]]; exists {
			sCnts[s[r]]++
			if sCnts[s[r]] == tCnts[s[r]] { // The count of char on both t and window sub-string are the same, increment has
				has++
			}
		}

		for has == need {
			if (r-l+1) < minLen {
				minLen = r-l+1
				minStr = s[l:r+1]	
			}

			if _, exists := tCnts[s[l]]; exists {
				sCnts[s[l]]--
				if sCnts[s[l]] < tCnts[s[l]] {
					has--
				}
			}
			// Move `l` forward	
			l++
		}
	}
	return minStr
}

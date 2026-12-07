/*
t=XYZ

s=OUZODYXAZV
     l
         r

need: 3
has: 2
str: ZODYX

tCnts
{
	X: 1	
	y: 1
	Z: 1
}

sCnts 
{
	Z: 0
	Y: 1
	X: 1
}

- If length of window (formed by l ~ r) is less than len(t),
  continue move `r`  pointer forward and increment sCnts[s[r]] count
- If length of window (formed by l ~ r) == len(t), 
  1. check 
*/
func minWindow(s string, t string) string {
	if len(t) > len(s) {
		return ""
	}
	sCnts := make(map[byte]int)
	tCnts := make(map[byte]int)

	// Count the char in `t` 
	for i := 0; i < len(t); i++ {
		tCnts[t[i]]++
	}

	l := 0	
	minStr := "" 
	minLen := math.MaxInt
	has, need := 0, len(tCnts)
	for r := 0; r < len(s); r++ {
		// If char is exists in tCnts, we increment the char count
		if _, exists := tCnts[s[r]]; exists {
			sCnts[s[r]]++
			if sCnts[s[r]] == tCnts[s[r]] {
				has++
			}
		}

		// If has == need, we start shrinking window until has != need
		for has == need {
			if len(s[l:r+1]) < minLen {
				minStr = s[l:r+1]
				minLen = len(minStr)
			}

			if _, exists := tCnts[s[l]]; exists {
				sCnts[s[l]]--
				if sCnts[s[l]] < tCnts[s[l]] {
					has--
				}
			}
			l++
		}
	}

	if minLen == math.MaxInt {
		return ""
	}

	return minStr
}

/*
s = "XYYX" k = 2
	 l
	    r
	
maxLen = 4

{
	X: 2 	
	Y: 2
}

- r-l+1 < 2, so we don't need to replace any char yet
- r-l+1 <= 2, don't need to replace any char yet
- r-l+1 > 2, most frequent char count 2, (r-l+1) - 2 < k 
- r-l+1 > 2, most freq char count 2, (r-l+1)-2 < k, k

s = AAABABB, k = 4
       l
	      r 
maxLen = 5
{
	A: 1 
	B: 3
}

- (r-l+1) - 3 <= 1, valid length
- (3-0+1) - 3 <= 1, valid length
- (4-0+1) - 4 <= 1, valid length
- (5-0+1) - 4 > 1, invalid length, move l forward
  (5-1+1) - 3 > 1, invalid length, move l forward
  (5-2+1) - 2 > 1, invalid length, move l forward
  (5-3+1) - 2 <= 1, valid length
- (6-3+1) - 4 < 1, valid length

*/
func characterReplacement(s string, k int) int {
	charCnts := [26]int{}	
	maxLen := 0
	l := 0	
	for r := 0; r < len(s); r++ {
		// Increment char count at r	
		charCnts[s[r] - 'A']++ 

		// If window length - most freq char <= k, that means
		// k is enough to replace the left over chars,  
		// store the max length.
		// if (r-l+1) - mostFreq(charCnts) <= k {
		// 	maxLen = max(maxLen, r-l+1)			
		// } else {
			// If `k` is not enough to replace the
			// the chars in the window excluding the
			// most freq chars, move l forward until
			// k is enough
				
			for l <= r && (r-l+1) - mostFreq(charCnts) > k {
				charCnts[s[l] - 'A']--	
				l++
			}

			maxLen = max(maxLen, r-l+1)
		// }
	}
	return maxLen
}

func mostFreq(freqs [26]int) int {
	maxFreq := 0
	for _, freq := range freqs {
		if freq > maxFreq {
			maxFreq = freq
		} 
	}
	return maxFreq
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}
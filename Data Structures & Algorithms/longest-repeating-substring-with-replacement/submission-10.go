/*
longest=math.MinInt
freqCount={X:1}
s = "XYYX", k=2
     l
	 r

r-l+1-1=0 <= k, valid
r-l+1-1=1 <= k, valid
r-l+1-2=1 <= k, valid
3-0+1-2=2 <= k, valid

*/
func characterReplacement(s string, k int) int {
	longest := math.MinInt
	freqCounts := [26]int{}
	l := 0
	for r := 0; r < len(s); r++ {
		// Increment freq count at s[r]
		freqCounts[s[r]-'A']++
		
		// Check if `r-l+1` is valid with replacement of `k` chars.
		for l <= r && (r-l+1) - mostFreq(freqCounts) > k {
			freqCounts[s[l]-'A']-- // decrease freq count @ l
			l++ // move l forward
		}

		longest = max(longest, r-l+1)
	}
	return longest
}


func mostFreq(freqCounts [26]int) int {
	maxFreq := 0
	for _, freq := range freqCounts {
		maxFreq = max(freq, maxFreq)
	}
	return maxFreq
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}
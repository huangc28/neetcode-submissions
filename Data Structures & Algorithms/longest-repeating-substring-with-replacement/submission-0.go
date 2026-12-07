/*
k=2
res=~0,~1,~2,~3,~4,5 
freqCouts={A:~1,~2,~3,2,B:~1,~2,3}
ABABBA
 l
     r
*/
func characterReplacement(s string, k int) int {
    freqCounts := make(map[byte]int)
    l := 0
    res := 0
    for r := 0; r < len(s); r++ {
        // Increment char count
        freqCounts[s[r]] += 1
        winLen := (r-l)+1

        // Valid window
        if winLen - mostFreqCount(freqCounts) <= k { 
            res = max(res, winLen)
            continue
        } 

        // Invalid window, move l pointer to the right until it's valid
        for l <= r && (r-l+1) - mostFreqCount(freqCounts) > k {
            freqCounts[s[l]] -= 1
            l += 1
        }
        res = max(res, r-l+1)
    }

    return res
}

func mostFreqCount(freqCounts map[byte]int) int {
    res := 0
    for _, c := range freqCounts {
        res = max(res, c)
    }    
    return res
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}
/*
s = "XYYX", k = 2
     l
        r
    
res = 4

{
    X: 2
    Y: 2
}

(r-l+1) - 1 = 0 <= 2, valid
(r-l+1) - 1 = 1 <= 2, valid
(r-l+1) - 2 = 2 <= 2, valid
(r-l+1) - 1 = 3 !<= 2, invalid, move l forward

*/
func characterReplacement(s string, k int) int {
    l, res := 0, 0
    freqMap := [26]int{}
    
    for r := 0; r < len(s); r++ {
        // Increment char at r count
        freqMap[s[r] - 'A'] += 1
        for l <= r && (r-l+1) - mostFreq(freqMap) > k {
            freqMap[s[l]-'A'] -= 1
            l+=1
        }
        res = max(res, r-l+1)
    }

    return res 
}

func mostFreq(freqMap [26]int) int {
    res := 0
    for _, c := range freqMap {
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

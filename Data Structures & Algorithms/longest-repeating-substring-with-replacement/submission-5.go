/*

maxLen = 0

s = "XYYX", k = 2
     l
     r

- 0-0+1 = 1, 1 - 1 > 2, no 
- 1-0+1 = 2, 2 - 1 > 2, no
- 2-0+1 = 3, 3 - 2 > 2, no
- 3-0+1 = 4, 4 - 2 > 2, no

{
    X: 2
    Y: 2
}

我們把 current length - most freq characters 就會是剩下我們需要 replace 的.
如果剩下我們可以 replace 的數量 > k, move l forward until we can replace 
all 剩下的 number.

AAABABB
l
r 

*/

func characterReplacement(s string, k int) int {
    l, maxLen := 0, 0
    freqMap := make(map[byte]int)

    for r := 0; r < len(s); r++ {
        // Increment freqMap at `r`
        freqMap[s[r] - 'A'] += 1
        for l <= r && (r-l+1) - mostFreq(freqMap) > k {
            freqMap[s[l] - 'A'] -= 1 // Move l forward, decrese s[l] count
            l += 1
        }
        maxLen = max(maxLen, (r-l+1))
    }

    return maxLen
}

func mostFreq(freqMap map[byte]int) int {
    maxFreq := 0
    for _, freq := range freqMap {
        maxFreq = max(maxFreq, freq)
    }
    return maxFreq
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}
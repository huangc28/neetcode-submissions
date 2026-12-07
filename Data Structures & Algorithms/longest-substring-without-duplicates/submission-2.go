/*
res = ~1,2
{}
dvdf
 ij
*/
func lengthOfLongestSubstring(s string) int {
    res := 0
    i := 0
    for i < len(s) {
        dupMap := map[byte]bool{}
        dupMap[s[i]] = true
        res = max(res, len(dupMap))

        j := i + 1
        for j < len(s) && !dupMap[s[j]] {
            dupMap[s[j]] = true
            res = max(res, len(dupMap))
            j+=1
        }
        i+=1
    }
    return res
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

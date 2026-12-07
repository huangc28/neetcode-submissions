func lengthOfLongestSubstring(s string) int {
    seen := make(map[byte]bool)
    l, r := 0, 0
    res := 0
    for r < len(s) {
        for seen[s[r]] {
            seen[s[l]] = false
            l+=1
        }

        seen[s[r]] = true
        res = max(res, r-l+1)
        r+=1
    }
    return res
}

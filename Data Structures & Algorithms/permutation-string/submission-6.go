func checkInclusion(s1 string, s2 string) bool {
    if len(s1) > len(s2) {
        return false
    }

    // Count char in s1
    s1Cnts := [26]int{}
    s2Cnts := [26]int{}

    for i := 0; i < len(s1); i++ {
        s1Cnts[s1[i] - 'a'] += 1
        s2Cnts[s2[i] - 'a'] += 1
    }

    if s1Cnts == s2Cnts {
        return true
    }

    l := 0
    for r := len(s1); r < len(s2); r++ {
        // Add right char to window counts
        s2Cnts[s2[r] - 'a'] += 1

        // Remove left char from window counts
        s2Cnts[s2[l] - 'a'] -= 1
        l += 1
        
        if s2Cnts == s1Cnts {
            return true
        }
    }

    return s2Cnts == s1Cnts
}

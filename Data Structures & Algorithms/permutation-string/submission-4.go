func checkInclusion(s1 string, s2 string) bool {
    if len(s1) > len(s2) {
        return false
    }    

    s1Count, s2Count := [26]int{}, [26]int{}

    for i := 0; i < len(s1); i++ {
        s1Count[s1[i] - 'a'] += 1
        s2Count[s2[i] - 'a'] += 1
    }

    matches := 0
    for i := 0; i < 26; i++ {
        if s1Count[i] == s2Count[i] {
            matches += 1
        }
    }

    for r := len(s1); r < len(s2); r++ {
        if matches == 26 {
            return true
        }

        l := r - len(s1)

        // Expand right, increment s2 count
        rightChar := s2[r]-'a'
        s2Count[rightChar] += 1
        if s1Count[rightChar] == s2Count[rightChar] {
            matches += 1
        } else if s1Count[rightChar] == s2Count[rightChar] - 1 { // It was matched, adding 1 become too many
            matches -= 1
        }

        // Shrink left, decrement s2 count
        leftChar := s2[l] - 'a'
        s2Count[leftChar] -= 1
        if s1Count[leftChar] == s2Count[leftChar] {
            matches += 1
        } else if s1Count[leftChar] == s2Count[leftChar] + 1 {
            matches -= 1
        }
    }

    return matches == 26
}

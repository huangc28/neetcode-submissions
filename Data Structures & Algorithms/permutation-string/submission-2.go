/*
abc
{a:1,b:1,c:1}

lecabee
l r
{l:1,e:1,c:1} -> matches 22
*/
func checkInclusion(s1 string, s2 string) bool {
    if len(s1) > len(s2) {
        return false
    }

    s1Count, s2Count := [26]int{}, [26]int{}

    for i := 0; i < len(s1); i++ { // Count s1 char and s2 chars for s1 range in s2
        s1Count[s1[i] - 'a'] += 1
        s2Count[s2[i] - 'a'] += 1
    }

    if matchCount(s1Count, s2Count) {
        return true
    } 

    for r := len(s1); r < len(s2); r++ {
        s2Count[s2[r] - 'a'] += 1
        s2Count[s2[r-len(s1)] - 'a'] -= 1

        if matchCount(s1Count, s2Count) { // iterate both count array to see if the count matches
            return true
        }
    } 

    return false
}

func matchCount(c1, c2 [26]int) bool {
    for i := 0; i < 26; i++ {
        if c1[i] != c2[i] {
            return false
        }
    }
    return true
}

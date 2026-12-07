/*
s1 = "abc"
s2 = "lecabee"
        l r
s1
{
    a: 1
    b: 1
    c: 1
}

s2
{
    a: 1
    l: 0
    e: 0
    c: 1
    b: 1
}

- Create a window in s2 with window range len(s1).
- Count the char cnts in s1 and s1 to see if they match.

*/
func checkInclusion(s1 string, s2 string) bool {
    if len(s1) > len(s2) {
        return false
    }

    s1Cnts := [26]int{}
    s2Cnts := [26]int{}

    for i := 0; i < len(s1); i++ {
        s1Cnts[s1[i] - 'a']++
        s2Cnts[s2[i] - 'a']++
    }

    if s1Cnts == s2Cnts {
        return true
    }

    l := 0
    for r := len(s1); r < len(s2); r++ {
        s2Cnts[s2[l] - 'a']--
        s2Cnts[s2[r] - 'a']++

        if s2Cnts == s1Cnts {
            return true
        }
        l++
    }
    return false
}

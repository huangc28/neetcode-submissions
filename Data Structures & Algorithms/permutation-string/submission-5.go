/*
s1 = abc
 
s2 = lecabee
       l
         r

s1Cnts = {
    a: 1,
    b: 1,
    c: 1,
}

s2Cnts = {
    l: 0
    e: 0
    c: 1
    a: 1
    b: 1
}

- 24 matches, r++, l++  
- 25 matches, r++, l++  
- 26 matches, found!

- 紀錄 s2 裡跟 s1 一樣的 substring 長度裡，有沒有 s1 的 permutation
- 要怎麼紀錄? 用一個 [26]int{} (因為 26 個英文字母) 紀錄 s2 在 s1 range 裡每個 char 的數量有沒有跟 s1 the char count 一樣。
  如果相同 return true
- When we move r forward, increase the char count of the char on the new position
- When we move l forward, decrease the char count of the char that `l` was previously on.
*/
func checkInclusion(s1 string, s2 string) bool {
    if len(s1) > len(s2) {
        return false
    }

    // Count char in s1
    s1Cnts := [26]int{}
    windowCnts := [26]int{}

    for i := 0; i < len(s1); i++ {
        s1Cnts[s1[i] - 'a'] += 1
        windowCnts[s2[i] - 'a'] += 1
    }

    if s1Cnts == windowCnts {
        return true
    }

    l := 0
    for r := len(s1); r < len(s2); r++ {
        // Add right char to window counts
        windowCnts[s2[r] - 'a'] += 1

        // Remove left char from window counts
        windowCnts[s2[l] - 'a'] -= 1
        l += 1
        
        if windowCnts == s1Cnts {
            return true
        }
    }

    return windowCnts == s1Cnts
}

/*
s1="abc"
s2="lecabee"
      l
	    r

- 首先長度要一樣, 所以 (r-l+1) == len(s1)
- check if permutation of s1 exists in substring of s2 formed by (r-l+1). 

charcount
{
 a: 0 
 b: 0
 c: 0
 ...
 z
}
- lec is not, move r++, l++
- eca is not, move r++, l++
- cab is perm of s1, return true

Example 2:
s1="abc"
s1="lecaabee"
         l
	       r 
- lec is not, move r++, l++
- eca is not, move r++, l++
- caa is not, move r++, l++
- aab is not, move r++, l++
- abe is not, move r++, l++
- bee is not, move r++, l++


*/
func checkInclusion(s1 string, s2 string) bool {
	if len(s2) < len(s1) {
		return false
	}
	s1CharCnt := [26]int{}
	s2CharCnt := [26]int{}
	
	for i := 0; i < len(s1); i++ {
		s1CharCnt[s1[i]-'a']++
	}

	r, l := 0, 0
	for l < len(s2)-len(s1)+1 {
		// if length of r-l+1 < len(s1), move r++
		// until r-l+1 == s1
		s2CharCnt[s2[r]-'a']++ // increase s2 char count
		if r-l+1 < len(s1) {
			r++
		} else {
			if isPerm(s2CharCnt, s1CharCnt) {
				return true
			} else { // s2 substring is not per of s1, move window forward
				s2CharCnt[s2[l]-'a']--
				l++
				r++
			}
		}
	}
	return false
}

// Both char count has to be the same
func isPerm(a, b [26]int) bool {
	for i := 0; i < 26; i++ {
		if a[i] != b[i] {
			return false
		}	
	}
	return true
}
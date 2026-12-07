/*
s="racecar"
   8024208
t="carrace"
   2088024

   8:2

lowercase english 0 ~ 25

*/
func isAnagram(s string, t string) bool {
	if len(s) < len(t) {
		return false
	}

	// Count chars in `s`
	scharcnts := [26]int{}
	for i := 0; i < len(s); i++ {
		scharcnts[s[i]-'a']++
	}

	// Count chars in `t`
	tcharcnts := [26]int{}
	for i := 0; i < len(t); i++ {
		tcharcnts[t[i]-'a']++
	}

	for i := 0; i < 26; i++ {
		if scharcnts[i] != tcharcnts[i] {
			return false
		}
	}

	return true
}

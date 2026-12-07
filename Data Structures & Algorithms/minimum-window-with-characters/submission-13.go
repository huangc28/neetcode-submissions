/*
s=OUZODYXAZV, 
  l
   r
  
t=XYZ

1. substring length formed by r-l+1 should be >= t. If not, r should keep moving forward
2. 數 t chars, 數 r-l+1 的 chars. 要是 t 的 every char counts exists substring 的 char counts, 那就代表 t exists in substring.   
3. 但是 2 確保, 不代表就是 minimum, 我們要把 l 往前移動. 如果 l 往前移動, substring containing t still valid, we update the minimum window substring. 要是 substring no longer contains t, move r forward until its valid that substring contains t.
4. iterate the above step until `r` reaches the end of `s`

*/
func minWindow(s string, t string) string {
	if len(s) < len(t) {
		return ""
	}
	
	// count chars in string `t` so we can compare `t` with `r-l+1` counts
	fixed := make(map[byte]int)
	for i := 0; i < len(t); i++ {
		fixed[t[i]]++
	}
	substr := make(map[byte]int) // count chars in substring formed by `r-l+1`
	
	res := ""
	l := 0	
	formed := 0
	for r := 0; r < len(s); r++ {
		// Increase s[r] count 
		substr[s[r]]++ 
		if substr[s[r]] == fixed[s[r]] {
			formed++
		}		
		// To short to validate or 
		if r-l+1 < len(t) {
			continue	
		} 

		for formed == len(fixed) {
			if res == "" || r-l+1 < len(res) { // If new valid substring is shorter than existing `res` update it
				res = s[l:r+1]	
			}
			substr[s[l]]--
			if substr[s[l]] < fixed[s[l]] {
				formed--
			}
			l++
		}
			
		// (r-l+1) contains `t`, we try to move `l` forward until (r-l+1) doesn't contain `t`
		// for containstr(substr, fixed) {
		// 	if res == "" || r-l+1 < len(res) { // If new valid substring is shorter than existing `res` update it
		// 		res = s[l:r+1]	
		// 	}
		// 	substr[s[l]]--
		// 	l++
		// }

		// when (r-l+1) doesn't contain `t`, above for statement won't execute, move `r` forward
	}

	return res
}

func containstr(scnt, tcnt map[byte]int) bool {
	for tchar, tcnt := range tcnt {
		if scnt[tchar] < tcnt {
			return false
		}
	}
	return true
}

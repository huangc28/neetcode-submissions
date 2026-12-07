/*
s="[]"
    i
['[']

- Iterate through bracket string
- 把 open bracket push 到 stack
- 如果遇到 close bracket, 到 stack[len(stack)-1] 去查是不是 matching open bracket.
- 是 matching open bracket, pop stack[len(stack)-1], 不是的話 return false
- 最後 return len(stack) == 0
*/
func isValid(s string) bool {
	if len(s) == 0 {
		return true
	}
	bracketmap := map[byte]byte {
		')': '(',
		'}': '{',
		']': '[',
	}
	stack := make([]byte, 0)
	for i := 0; i < len(s); i++ {
		// if char is open bracket, push to stack
		if _, exists := bracketmap[s[i]]; !exists {
			stack = append(stack, s[i])
			continue
		}

		if len(stack) == 0 {
			return false
		}

		// If last element in stack matches the corresponding open bracket, pop the last element in the stack
		if stack[len(stack)-1] != bracketmap[s[i]] {
			return false
		} 
		stack = stack[:len(stack)-1]	
	}
	return len(stack) == 0
}

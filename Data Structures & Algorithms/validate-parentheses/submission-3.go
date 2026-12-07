// "[]"
// []
// "([{}])" 
// ['(']
var pmap = map[byte]byte{
    ')': '(',
    '}': '{',
    ']': '[',
}
func isValid(s string) bool {
    stack := make([]byte, 0, len(s))

    for i := 0; i < len(s); i++ {
        // If byte is open byte, push to stack 
        openChar, isClose := pmap[s[i]]
        if !isClose {
            stack = append(stack, s[i])
            continue
        }

        // if byte is close byte.
        if len(stack) == 0 || stack[len(stack)-1] != openChar { 
            return false 
        }
        stack = stack[:len(stack)-1]
    }

    return len(stack) == 0
}
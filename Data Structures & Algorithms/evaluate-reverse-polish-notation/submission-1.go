// [9,4]
// 1. If char is a number from 0 ~ 9, push the number to stack
// 2. If char is an operator, pop stack[len(stack)-1] {operate} stack[len(stack)-2]
//    and push the result back to stack.
// 3. result should be the first element in the stack
var opsMap = map[string]bool{
    "+": true,
    "-": true,
    "*": true,
    "/": true,
}

func evalRPN(tokens []string) int {
    stack := make([]int, 0)

    for _, token := range tokens {
        if isOperator(token) {
            num1, num2 := stack[len(stack)-1], stack[len(stack)-2]
            ans := operates(token, num2, num1)
            stack = stack[:len(stack)-2]
            stack = append(stack, ans)
        } else {
            dig, _ := strconv.Atoi(token)
            stack = append(stack, dig)
        }
    }

    return stack[len(stack)-1]
}

func isOperator(token string) bool {
    _, exists := opsMap[token]
    return exists
}

func operates(operator string, num1, num2 int) int {
    switch operator {
        case "+": 
            return num1+num2
        case "-": 
            return num1-num2
        case "*": 
            return num1*num2
        default: 
            return num1/num2
    }
}

/*
[1,2,+,3,*,4,-]
             i

stack=[5]
1. +, pop 2 and 1, 1+2=3, 3 push back to stack
2. push 3 to stack
3. 3*3=9, push 9 back to stack 
4. push 4 to stack
5. 9-4=5

- 當 encounter numeric, push to stack
- 當 encounter +,-,*,-, push len(stack)-1, len(stack)-2
  丟到一個 operate function 裡 (operand1, operand2, operator)
- 算完後, 把 result push 進 stack
- return stack[len(stack)-1]
*/
func operate(op1, op2 int, operator string) int {
	switch operator {
		case "+":
			return op1 + op2
		case "-":
			return op1 - op2
		case "*":
			return op1 * op2
		case "/":
			return op1 / op2
		default: 
			panic("invalid operator")
	}	
}

func evalRPN(tokens []string) int {
	stack := make([]int, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		num, err := strconv.Atoi(tokens[i])
		if err == nil { // If encounter numeric str.
			stack = append(stack, num)
		} else { // If encounter operator,  
			// pop 2 numbers out from the stack
			op1, op2 := stack[len(stack)-2], stack[len(stack)-1]
			res := operate(op1, op2, tokens[i])
			stack = stack[:len(stack)-2]	
			stack = append(stack, res)
		}
	}
	return stack[len(stack)-1]
}

/*
push 1
push 2
push 0
getMin
pop
top
getMin

- 問題是在每一個的 push / pop, 我們要怎麼 update min value in stack?
- create 一個 map 記住 `當我被 push 進來時 previous min position 是哪個?` 這樣當此 value 被 pop 時, min value 要 update 成什麼?
- 當新的 value 被 push 進 stack, compare max(new_value, current_max_value). 要是 ㄎ  

minPos=~math.MaxInt, ~2,0
stack=[1,2]
prevminmap
{
	0: null	
	1: 0
}

*/
type MinStack struct {
	// Remember the minimum value position in stack
	minPos int
	// Stack itself
	stack []int
	// Remember the minium value position before current value being pushed to stack
	minMap map[int]int
}

func Constructor() MinStack {
	return MinStack{
		minPos: math.MaxInt ,
		stack: make([]int, 0),
		minMap: make(map[int]int),
	}
}

func (this *MinStack) Push(val int) {
	// push value to stack
	this.stack = append(this.stack, val)

	// set the previous minimum value position when current value is pushed to the stack
	this.minMap[len(this.stack)-1] = this.minPos

	// compare if new value if smaller than current min value
	if this.minPos == math.MaxInt || val < this.stack[this.minPos] {
		this.minPos = len(this.stack)-1
	}
}

func (this *MinStack) Pop() {
	last := len(this.stack)-1 // Retrieve the prev min value position when last value was pushed to stack
	this.minPos = this.minMap[last]
	this.stack = this.stack[:len(this.stack)-1]
	delete(this.minMap, last)
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1]
}

func (this *MinStack) GetMin() int {
	return this.stack[this.minPos]
}

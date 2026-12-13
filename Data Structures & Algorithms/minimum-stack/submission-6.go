/*
min=~math.MaxInt, 1
stack=[1,~2,~0]
minmap={ // Remember the min value when a new value is pushed
 0: 1,
 ~1: 1,
 ~2: 0,
}
*/
type MinStack struct {
	stack []int
	posmin map[int]int
	min int
}

func Constructor() MinStack {
	return MinStack{
		stack: make([]int, 0),	
		posmin: make(map[int]int),
		min: math.MaxInt,
	}
}

func (this *MinStack) Push(val int) {
	this.stack = append(this.stack, val)	
	if val < this.min {
		this.min = val
	}
	this.posmin[len(this.stack)-1] = this.min
}

func (this *MinStack) Pop() {
	delete(this.posmin, len(this.stack)-1)
	this.stack = this.stack[:len(this.stack)-1]
	if len(this.stack) == 0 {
		this.min = math.MaxInt
		return 
	}
	this.min = this.posmin[len(this.stack)-1]
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1]
}

func (this *MinStack) GetMin() int {
	return this.min
}

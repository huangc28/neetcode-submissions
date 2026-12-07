// min: 2
// [1,2, ~0]
// minMap = {
//   0: 0
//   1: 0
//   ~2: 2
// }
// getMin: stack[minMap[len(stack)-1]] = 0
// pop
// top: 2
// getMin: stack[minMap[len(stack)-1]] = 1
type MinStack struct {
    minValPos int

    stack []int
    // Record the position of min pos when value is push to the stack
    minMap map[int]int
}

func Constructor() MinStack {
    return MinStack{
        stack: make([]int, 0),
        minMap: make(map[int]int),
    }
}

func (this *MinStack) Push(val int) {
    if len(this.stack) == 0 {
        this.minValPos = 0
        this.stack = append(this.stack, val)
        this.minMap[0] = 0
        return
    }

    if val < this.stack[this.minValPos] {
        this.stack = append(this.stack, val)
        this.minValPos = len(this.stack)-1 
        this.minMap[len(this.stack)-1] = this.minValPos
    } else {
        this.stack = append(this.stack, val)
        this.minMap[len(this.stack)-1] = this.minValPos
    }
}

func (this *MinStack) Pop() {
    lastPos := len(this.stack) - 1    
    this.minValPos = this.minMap[lastPos - 1]
    this.stack = this.stack[:lastPos]
    delete(this.minMap, lastPos)
}

func (this *MinStack) Top() int {
    lastPos := len(this.stack) - 1
    return this.stack[lastPos]
}

func (this *MinStack) GetMin() int {
    lastPos := len(this.stack) - 1
    return this.stack[this.minMap[lastPos]]
}

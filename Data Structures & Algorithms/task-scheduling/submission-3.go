/*
priority queue problem. maxHeap

1. 算出每個 task 的 frequency
2. 優先處理 high freq 的 task. 所以我們使用 maxHeap 來 heapify tasks
3. Pop highest freq task from maxHeap. deduct task freq by 1. time += 1
4. 要是 task freq > 0, push task back to queue, 把下次可以回來的時間也一起 push 進去 (n+time).
5. 每一輪檢查 queue top element，如果是 cooldown over 就把他加回來

n = 2

Heap:

Queue: []

t = 1
t = 2
t = 3
t = 4
t = 5

XYX
123
34

*/

type MaxHeap []int
func (h MaxHeap) Len() int {
	return len(h)
}
func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h MaxHeap) Less(i, j int) bool {
	return h[i] > h[j]
}
func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(int))	
}
func (h *MaxHeap) Pop() any {
	last := (*h)[len(*h)-1]	
	*h = (*h)[:len(*h)-1]
	return last
}

func leastInterval(tasks []byte, n int) int {
	// Calc the frequency of each task
	freqMap := make(map[byte]int)
	for _, task := range tasks {
		freqMap[task - 'A'] += 1
	}

	// Collect only the freq only to heapify maxHeap. We don't care about the task name.
	maxHeap := make(MaxHeap, 0, len(tasks))
	for _, freq := range freqMap {
		maxHeap = append(maxHeap, freq)
	}

	heap.Init(&maxHeap) // Heapfiy freqs to maxheap. 
	queue := make([][]int, 0) // Init queue to store the task and it's cd time
	time := 0 // Init time line

	for maxHeap.Len() > 0 || len(queue) > 0 {
		time += 1

		if maxHeap.Len() > 0 {
			taskFreq := heap.Pop(&maxHeap).(int) // Pop the highest freq task from maxHeap 
			taskFreq -= 1
			if taskFreq > 0 { // Task not done yet, we push it back to queue
				queue = append(queue, []int{taskFreq, time+n})	
			}
		}
		

		// Check if the cooldown time of first element from queue is available. 
		// If it is, push it back to the maxHeap
		if len(queue) > 0 && queue[0][1] == time {
			availTaskFreq := queue[0][0] // Get the available task from queue
			queue = queue[1:] // Pop it out
			heap.Push(&maxHeap, availTaskFreq) // Push the task back to maxHeap for next execution
		}
	}
	
	return time
}

type MaxHeap []int
func (h MaxHeap) Len() int {
	return len(h)
}
func (h MaxHeap) Less(i, j int) bool {
	return h[i] > h[j]	
}
func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *MaxHeap) Pop() any {
	last := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return last
}

func lastStoneWeight(stones []int) int {
	maxHeap := MaxHeap(stones)
	heap.Init(&maxHeap)

	if len(maxHeap) == 0 {
		return 0
	}
	
	// For loop until number of stones <  2
	for maxHeap.Len() >= 2 {
		x := heap.Pop(&maxHeap)
		y := heap.Pop(&maxHeap)

		diff := absDiff(x.(int), y.(int)) // Calc the diff between 2 largest stones
		if diff > 0 {
			heap.Push(&maxHeap, diff)
		}
	}

	if maxHeap.Len() == 1 {
		return maxHeap[0]
	}

	return 0
}

func absDiff(i, j int) int {
	if i > j {
		return i - j
	}
	return j - i
}
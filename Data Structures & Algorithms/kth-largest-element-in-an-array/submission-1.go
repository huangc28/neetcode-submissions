/*
heap
	Push: Log(n)
	Pop: Log(n)

solve it with maxHeap
*/

type MaxHeap []int

func (h MaxHeap) Less(i, j int) bool {
	return h[i] > h[j]
}
func (h MaxHeap) Len() int {
	return len(h)
}
func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *MaxHeap) Pop() any {
	n := (*h)[len(*h)-1]
	(*h) = (*h)[:len(*h)-1]
	return n
}
func (h *MaxHeap) Push(i any) {
	(*h) = append(*h, i.(int))	
}

func findKthLargest(nums []int, k int) int {
	h := MaxHeap(nums)	
	heap.Init(&h)

	for k-1 > 0 {
		heap.Pop(&h)
		k--
	}

	return h[0]
}

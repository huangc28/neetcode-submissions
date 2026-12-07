// [3,3,2,1]
type MinHeap []int

func (h MinHeap) Len() int {
	return len(h)
}
func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]	
}
func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *MinHeap) Pop() any {
	last := (*h)[len(*h)-1]	
	*h = (*h)[:len(*h)-1]	
	return last
}

type KthLargest struct {
	minHeap MinHeap
	k int
}


func Constructor(k int, nums []int) KthLargest {
	minHeap := MinHeap(nums)
	heap.Init(&minHeap)
	return KthLargest{
		minHeap: minHeap,
		k: k,
	}
}

func (this *KthLargest) Add(val int) int {
	heap.Push(&this.minHeap, val)
	for this.minHeap.Len() > this.k {
		heap.Pop(&this.minHeap)	
	}
	return this.minHeap[0] // 第 k 大	
}

/*
    [1, 3, 2, 7, 4, 5]

	maxHeap    minHeap
	
	[1,2,4]     [3,7,5]

- num > top of minHeap, push num to minHeap
- len(minHeap) == 0, push num to maxHeap
- num <= top of minHeap, push num to maxHeap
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

type MinHeap []int
func (h MinHeap) Len() int {
	return len(h)
}
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}
func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *MinHeap) Pop() any {
	last := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return last
}

type MedianFinder struct {
	maxHeap MaxHeap // store smaller part of array
	minHeap MinHeap // store larger part of array 
}

func Constructor() MedianFinder {
	return MedianFinder{
		maxHeap: MaxHeap{},	
		minHeap: MinHeap{},
	}
}

func absDiff(i, j int) int {
	if i > j {
		return i-j
	}
	return j-i
}

func (this *MedianFinder) AddNum(num int)  {
	// Decide which heap to add the number to.
	if this.minHeap.Len() == 0 {
		heap.Push(&this.maxHeap, num)
	} else if num > this.minHeap[0] {
		heap.Push(&this.minHeap, num)
	} else {
		heap.Push(&this.maxHeap, num)
	}

	// Rebalance, find the abs diff between maxHeap and minHeap, until abs diff < 2
	for absDiff(this.maxHeap.Len(), this.minHeap.Len()) > 1 {
		if this.maxHeap.Len() > this.minHeap.Len() {
			n := heap.Pop(&this.maxHeap)
			heap.Push(&this.minHeap, n.(int))
		} else {
			n := heap.Pop(&this.minHeap)
			heap.Push(&this.maxHeap, n.(int))
		}
	}
}

func (this *MedianFinder) FindMedian() float64 {
	if this.minHeap.Len() > this.maxHeap.Len() {
		return float64(this.minHeap[0])
	}

	if this.maxHeap.Len() > this.minHeap.Len() {
		return float64(this.maxHeap[0])
	}

	l := this.maxHeap[0]	
	r := this.minHeap[0]	
	res := (float64(l) + float64(r)) / 2
	return res
}



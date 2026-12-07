/*
We use minHeap ds to solve this problem. As we push the cord to minHeap, we'll calc the
distance to the origin to construct a valid minHeap based on distance to origin.
The top most cord will be the closest cord to the origin. Thus we pop `k` times to get
`k` closest points to the origin (0, 0).
*/

type Point struct {
	Cord []int // Store coordinate of the point	
	Dist int // Distance to the origin
}

type MinHeap []Point
func (h MinHeap) Len() int {
	return len(h)
}
func (h MinHeap) Less(i, j int) bool {
	return h[i].Dist < h[j].Dist
}
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]	
}
func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(Point))	
}
func (h *MinHeap) Pop() any {	
	last := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return last
}

func kClosest(points [][]int, k int) [][]int {
	minHeap := make(MinHeap, 0, len(points)) // Init minHeap array
	for _, point := range points { // Push point to minHeap array to heapify minHeap
		heap.Push(
			&minHeap, 
			Point{
				Cord: point,				
				Dist: calcDistToOrigin(point),
			},
		)
	}

	res := make([][]int, 0)
	for k > 0 {
		out := heap.Pop(&minHeap)	
		point := out.(Point)
		res = append(res, point.Cord)
		k--
	}

	return res
}


func calcDistToOrigin(coord []int) int {
	x := coord[0]	
	y := coord[1]	
	return x*x + y*y
}
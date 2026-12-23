type IntHeap []int

func (h IntHeap) Len() int {
	return len(h)
}

func (h IntHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h IntHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)

	x := old[n-1]
	*h = old[:n-1]

	return x
}

func findKthLargest(nums []int, k int) int {
	minHeap := IntHeap{}
	heap.Init(&minHeap)

	for _, num := range nums {
		heap.Push(&minHeap, num)
		if minHeap.Len() > k {
			heap.Pop(&minHeap)
		}
	}
	return heap.Pop(&minHeap).(int)
}

package heapUtils

type Entry struct {
	Key   int
	Value int
}

type EntryHeap struct {
	Items []Entry
	Max   bool
}

func (h EntryHeap) Len() int { return len(h.Items) }
func (h EntryHeap) Less(i, j int) bool {
	if h.Max {
		return h.Items[i].Value > h.Items[j].Value
	}

	return h.Items[i].Value < h.Items[j].Value
}

func (h EntryHeap) Swap(i, j int) {
	h.Items[i], h.Items[j] = h.Items[j], h.Items[i]
}

func (h *EntryHeap) Push(x any) {
	h.Items = append(h.Items, x.(Entry))
}

func (h *EntryHeap) Pop() any {
	old := h.Items
	n := len(old)
	item := old[n-1]
	h.Items = old[:n-1]
	return item
}

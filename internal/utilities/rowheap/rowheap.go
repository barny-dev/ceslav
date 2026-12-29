package rowheap

import (
	"container/heap"
	"github.com/barny-dev/ceslav/internal/utilities/row"
	"github.com/barny-dev/ceslav/internal/utilities/sortfunction"
)

type entry struct {
	row   row.Row
	order int
}

type RowHeap struct {
	storage  []entry
	next     int
	sortFunc sortfunction.SortFunction
}

func New(sortFunc sortfunction.SortFunction) *RowHeap {
	return &RowHeap{
		storage:  make([]entry, 0),
		sortFunc: sortFunc,
	}
}

func (rh *RowHeap) Push(x any) {
	rh.storage = append(rh.storage, entry{row: x.(row.Row), order: rh.next})
	rh.next++
}

func (rh *RowHeap) Pop() any {
	n := len(rh.storage)
	x := rh.storage[n-1].row
	rh.storage = rh.storage[0 : n-1]
	return x
}

func (rh *RowHeap) PushRow(row row.Row) {
	heap.Push(rh, row)
}

func (rh *RowHeap) PopRow() row.Row {
	return heap.Pop(rh).(row.Row)
}

func (rh *RowHeap) Len() int {
	return len(rh.storage)
}

func (rh *RowHeap) Less(i, j int) bool {
	a, b := rh.storage[i], rh.storage[j]
	ord := rh.sortFunc(a.row, b.row)
	if ord == sortfunction.OrdEQ {
		return a.order < b.order
	}
	return ord <= sortfunction.OrdLE
}

func (rh *RowHeap) Swap(i, j int) {
	rh.storage[i], rh.storage[j] = rh.storage[j], rh.storage[i]
}

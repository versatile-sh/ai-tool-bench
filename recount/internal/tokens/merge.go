package tokens

import "container/heap"

type pair struct {
	rank, left, end int
}

type pairQueue []pair

func (q pairQueue) Len() int { return len(q) }

func (q pairQueue) Less(i, j int) bool {
	if q[i].rank != q[j].rank {
		return q[i].rank < q[j].rank
	}
	return q[i].left < q[j].left
}

func (q pairQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }

func (q *pairQueue) Push(x any) { *q = append(*q, x.(pair)) }

func (q *pairQueue) Pop() any {
	last := len(*q) - 1
	x := (*q)[last]
	*q = (*q)[:last]
	return x
}

func countMerged(piece string, ranks map[string]int) int {
	if _, whole := ranks[piece]; whole {
		return 1
	}
	size := len(piece)
	next := make([]int, size+1)
	previous := make([]int, size+1)
	alive := make([]bool, size+1)
	for i := range next {
		next[i], previous[i], alive[i] = i+1, i-1, i < size
	}
	queue := &pairQueue{}
	propose := func(left int) {
		if left < 0 || next[left] >= size {
			return
		}
		end := next[next[left]]
		if rank, ok := ranks[piece[left:end]]; ok {
			heap.Push(queue, pair{rank, left, end})
		}
	}
	for i := range size {
		propose(i)
	}
	parts := size
	for queue.Len() > 0 {
		best := heap.Pop(queue).(pair)
		if !alive[best.left] || next[best.left] >= size || next[next[best.left]] != best.end {
			continue
		}
		alive[next[best.left]] = false
		next[best.left] = best.end
		previous[best.end] = best.left
		parts--
		propose(best.left)
		propose(previous[best.left])
	}
	return parts
}

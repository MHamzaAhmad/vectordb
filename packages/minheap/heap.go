package minheap

type Item struct {
	Score float64
	Data  string
}

type MinHeap []Item

func (m *MinHeap) Push(item Item, k int) {
	if len(*m) < k {
		*m = append(*m, item)
		m.bubbleUp()
	} else {
		if (*m)[0].Score < item.Score {
			(*m)[0] = item
			m.sinkDown()
		}
	}
}

func (m *MinHeap) bubbleUp() {
	i := len(*m) - 1

	for i > 0 {
		parent := (i - 1) / 2

		if (*m)[parent].Score > (*m)[i].Score {
			(*m)[i], (*m)[parent] = (*m)[parent], (*m)[i]
		} else {
			break
		}

		i = parent
	}
}

func (m *MinHeap) sinkDown() {
	current := 0
	left := 1
	right := 2

	for left < len(*m) {
		var smaller int

		if left < len(*m) && right >= len(*m) {
			smaller = left
		} else if left >= len(*m) && right >= len(*m) {
			break
		} else if (*m)[left].Score < (*m)[right].Score {
			smaller = left
		} else {
			smaller = right
		}

		if (*m)[current].Score > (*m)[smaller].Score {
			(*m)[current], (*m)[smaller] = (*m)[smaller], (*m)[current]
		} else {
			break
		}

		current = smaller
		left = (2 * smaller) + 1
		right = (2 * smaller) + 2
	}
}

package hub

import "sync"

// inputQueue holds what a page typed or pasted until the terminal takes it, up to limit bytes.
type inputQueue struct {
	ready chan struct{}

	mu      sync.Mutex
	waiting []inbound
	size    int
	limit   int
}

func newInputQueue(limit int) *inputQueue {
	return &inputQueue{ready: make(chan struct{}, 1), limit: limit}
}

func (q *inputQueue) push(in inbound) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.size+len(in.data) > q.limit {
		return false
	}
	q.waiting = append(q.waiting, in)
	q.size += len(in.data)
	select {
	case q.ready <- struct{}{}:
	default:
	}
	return true
}

func (q *inputQueue) pop() (in inbound, any bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.waiting) == 0 {
		return inbound{}, false
	}
	in = q.waiting[0]
	q.waiting[0] = inbound{}
	q.waiting = q.waiting[1:]
	q.size -= len(in.data)
	return in, true
}

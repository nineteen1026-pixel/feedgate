// Package buffer provides the bounded staging area that sits between the
// ingest side of the gateway and the delivery workers.
//
// Producers push items until the configured capacity is reached, a delivery
// worker periodically drains the whole batch and ships it downstream.
package buffer

import (
	"fmt"
	"sync"
)

// Item is a single queued message.
type Item struct {
	ID    string
	Topic string
	Body  string
}

// String renders the item for log lines.
func (it Item) String() string {
	return fmt.Sprintf("%s[%s]", it.Topic, it.ID)
}

// Ring is a bounded, batch oriented staging buffer.
//
// The zero value is not usable, call NewRing instead.
type Ring struct {
	mu      sync.Mutex
	cap     int
	buf     []Item
	dropped int
	total   int
}

// NewRing returns a buffer holding at most capacity pending items.
func NewRing(capacity int) *Ring {
	if capacity <= 0 {
		capacity = 1
	}
	return &Ring{cap: capacity, buf: make([]Item, 0, capacity)}
}

// Cap reports the configured capacity.
func (r *Ring) Cap() int { return r.cap }

// Push appends it to the pending batch. It reports false when the buffer is
// already full, in which case the item is counted as dropped.
func (r *Ring) Push(it Item) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) >= r.cap {
		r.dropped++
		return false
	}
	r.buf = append(r.buf, it)
	r.total++
	return true
}

// PushAll pushes every item and returns how many were accepted.
func (r *Ring) PushAll(items []Item) int {
	accepted := 0
	for _, it := range items {
		if r.Push(it) {
			accepted++
		}
	}
	return accepted
}

// Len reports how many items are pending.
func (r *Ring) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.buf)
}

// Dropped reports how many items were rejected because the buffer was full.
func (r *Ring) Dropped() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.dropped
}

// Total reports how many items were accepted over the lifetime of the ring.
func (r *Ring) Total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.total
}

// Drain removes every pending item and hands the batch to the caller. The
// returned batch is nil when nothing was pending.
//
// The returned slice owns its backing array: after Drain the ring allocates a
// fresh backing array, so subsequent Push/Drain batches can never alias the
// one handed to the caller. That lets a worker deliver this batch out from
// under the lock without a producer's next batch silently overwriting it.
func (r *Ring) Drain() []Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) == 0 {
		return nil
	}
	out := r.buf
	r.buf = make([]Item, 0, r.cap)
	return out
}

// Topics reports the distinct topics currently pending, in insertion order.
func (r *Ring) Topics() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := make(map[string]bool, len(r.buf))
	out := make([]string, 0, len(r.buf))
	for _, it := range r.buf {
		if seen[it.Topic] {
			continue
		}
		seen[it.Topic] = true
		out = append(out, it.Topic)
	}
	return out
}

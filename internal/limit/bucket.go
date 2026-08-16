// Package limit implements the delivery quota accounting used by the gateway.
//
// Every tenant (or channel) owns a Bucket that tracks how much of a fixed
// quota has already been consumed inside the current window. Buckets are
// meant to be shared by all sender goroutines of a tenant, so every exported
// method is safe for concurrent use.
package limit

import (
	"fmt"
	"sort"
	"sync"
)

// Bucket is a fixed size quota counter for a single tenant or channel.
//
// The zero value is not usable, call NewBucket instead.
type Bucket struct {
	mu     sync.Mutex
	name   string
	limit  int
	used   int
	denied int
}

// NewBucket returns a bucket that admits at most limit units per window.
// A non positive limit is normalised to zero, which rejects everything.
func NewBucket(name string, limit int) *Bucket {
	if limit < 0 {
		limit = 0
	}
	return &Bucket{name: name, limit: limit}
}

// Name reports the identifier the bucket was created with.
func (b *Bucket) Name() string { return b.name }

// Limit reports the configured quota of the window.
func (b *Bucket) Limit() int { return b.limit }

// Allow charges n units against the bucket and reports whether the charge
// fit inside the remaining quota. A charge that does not fit is rejected as
// a whole, partial admission is never performed.
//
// The read-check-update is performed under a single critical section: the
// quota check must see the same used counter that the subsequent write
// mutates, otherwise concurrent senders each snapshot a stale used value,
// all pass the limit check, and clobber one another's write — admitting
// past the quota and losing accounting.
func (b *Bucket) Allow(n int) bool {
	if n <= 0 {
		return false
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.used+n > b.limit {
		b.denied++
		return false
	}

	b.used += n
	return true
}

// Used reports how many units have been admitted in the current window.
func (b *Bucket) Used() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// Denied reports how many charges have been rejected in the current window.
func (b *Bucket) Denied() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.denied
}

// Remaining reports the quota still available in the current window.
func (b *Bucket) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used >= b.limit {
		return 0
	}
	return b.limit - b.used
}

// Reset starts a new window, clearing usage and rejection counters.
func (b *Bucket) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used = 0
	b.denied = 0
}

// String renders the bucket state for log lines.
func (b *Bucket) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return fmt.Sprintf("%s %d/%d", b.name, b.used, b.limit)
}

// Registry keeps one bucket per named tenant.
type Registry struct {
	mu      sync.Mutex
	limit   int
	buckets map[string]*Bucket
}

// NewRegistry returns a registry handing out buckets of the given size.
func NewRegistry(limit int) *Registry {
	return &Registry{limit: limit, buckets: make(map[string]*Bucket)}
}

// Bucket returns the bucket of name, creating it on first use.
func (r *Registry) Bucket(name string) *Bucket {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.buckets[name]
	if !ok {
		b = NewBucket(name, r.limit)
		r.buckets[name] = b
	}
	return b
}

// Names returns the known tenant names in a stable order.
func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.buckets))
	for name := range r.buckets {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

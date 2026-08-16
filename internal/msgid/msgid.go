// Package msgid derives stable message identifiers and remembers the ones
// already seen, so that a redelivered message is not shipped twice.
package msgid

import (
	"hash/fnv"
	"strconv"
	"strings"
	"sync"
)

// New derives a stable identifier from the given parts. The same parts in
// the same order always produce the same identifier.
func New(parts ...string) string {
	h := fnv.New64a()
	for i, p := range parts {
		if i > 0 {
			h.Write([]byte{0})
		}
		h.Write([]byte(p))
	}
	return strconv.FormatUint(h.Sum64(), 16)
}

// Short returns the display form of an identifier, at most 8 characters.
func Short(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}

// Set remembers a bounded number of identifiers in insertion order and
// evicts the oldest entry once the capacity is exceeded.
//
// The zero value is not usable, call NewSet instead.
type Set struct {
	mu    sync.Mutex
	cap   int
	seen  map[string]struct{}
	order []string
	hits  int
}

// NewSet returns a set remembering at most capacity identifiers.
func NewSet(capacity int) *Set {
	if capacity <= 0 {
		capacity = 1
	}
	return &Set{cap: capacity, seen: make(map[string]struct{}, capacity)}
}

// Seen records id and reports whether it had already been recorded.
func (s *Set) Seen(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seen[id]; ok {
		s.hits++
		return true
	}
	s.seen[id] = struct{}{}
	s.order = append(s.order, id)
	if len(s.order) > s.cap {
		oldest := s.order[0]
		s.order = append(s.order[:0:0], s.order[1:]...)
		delete(s.seen, oldest)
	}
	return false
}

// Contains reports whether id is currently remembered, without recording it.
func (s *Set) Contains(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.seen[id]
	return ok
}

// Len reports how many identifiers are currently remembered.
func (s *Set) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.seen)
}

// Hits reports how many duplicates have been filtered out.
func (s *Set) Hits() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits
}

// Keys returns the remembered identifiers, oldest first.
func (s *Set) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.order))
	copy(out, s.order)
	return out
}

// Join renders the parts of a compound identifier for logging.
func Join(parts ...string) string { return strings.Join(parts, "/") }

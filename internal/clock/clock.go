// Package clock abstracts the time source of the gateway so that window
// rollover and retry back off can be exercised without sleeping.
package clock

import (
	"sync"
	"time"
)

// Clock is the minimal time source the gateway depends on.
type Clock interface {
	Now() time.Time
}

// System is a Clock backed by the wall clock.
type System struct{}

// Now returns the current wall clock time.
func (System) Now() time.Time { return time.Now() }

// Manual is a Clock whose value only moves when the test asks for it.
//
// The zero value starts at the zero time and is ready to use.
type Manual struct {
	mu  sync.Mutex
	now time.Time
}

// NewManual returns a manual clock positioned at start.
func NewManual(start time.Time) *Manual {
	return &Manual{now: start}
}

// Now returns the current position of the manual clock.
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

// Advance moves the clock forward by d and returns the new position.
func (m *Manual) Advance(d time.Duration) time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(d)
	return m.now
}

// Set moves the clock to t.
func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = t
}

// Window tracks a fixed length interval and reports when it rolls over.
type Window struct {
	clk    Clock
	size   time.Duration
	start  time.Time
	rounds int
}

// NewWindow returns a window of the given size anchored at the current time
// of clk.
func NewWindow(clk Clock, size time.Duration) *Window {
	if size <= 0 {
		size = time.Second
	}
	return &Window{clk: clk, size: size, start: clk.Now()}
}

// Rolled reports whether the window elapsed since the last call. Every
// rollover re-anchors the window at the current time.
func (w *Window) Rolled() bool {
	now := w.clk.Now()
	if now.Sub(w.start) < w.size {
		return false
	}
	w.start = now
	w.rounds++
	return true
}

// Rounds reports how many rollovers happened so far.
func (w *Window) Rounds() int { return w.rounds }

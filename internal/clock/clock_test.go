package clock

import (
	"testing"
	"time"
)

var base = time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)

func TestManualAdvance(t *testing.T) {
	m := NewManual(base)
	if !m.Now().Equal(base) {
		t.Fatalf("Now() = %v, want %v", m.Now(), base)
	}

	m.Advance(90 * time.Second)
	if got := m.Now(); !got.Equal(base.Add(90 * time.Second)) {
		t.Fatalf("Advance 之后 Now() = %v", got)
	}

	m.Set(base)
	if got := m.Now(); !got.Equal(base) {
		t.Fatalf("Set 之后 Now() = %v", got)
	}
}

func TestWindowRolls(t *testing.T) {
	m := NewManual(base)
	w := NewWindow(m, time.Minute)

	if w.Rolled() {
		t.Fatal("窗口刚建立就翻滚了")
	}
	m.Advance(59 * time.Second)
	if w.Rolled() {
		t.Fatal("未满一分钟就翻滚了")
	}
	m.Advance(time.Second)
	if !w.Rolled() {
		t.Fatal("满一分钟未翻滚")
	}
	if w.Rolled() {
		t.Fatal("翻滚后未重新锚定")
	}
	if got := w.Rounds(); got != 1 {
		t.Fatalf("Rounds() = %d, want 1", got)
	}
}

func TestWindowNormalisesSize(t *testing.T) {
	m := NewManual(base)
	w := NewWindow(m, 0)
	m.Advance(time.Second)
	if !w.Rolled() {
		t.Fatal("非法窗口长度未回落到 1s")
	}
}

func TestSystemClockMoves(t *testing.T) {
	var c Clock = System{}
	if c.Now().IsZero() {
		t.Fatal("System.Now() 返回零值")
	}
}

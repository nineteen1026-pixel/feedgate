package msgid

import "testing"

func TestNewIsStable(t *testing.T) {
	a := New("ops.alert", "disk full")
	b := New("ops.alert", "disk full")
	if a != b {
		t.Fatalf("同样的输入得到不同 id: %q vs %q", a, b)
	}
	if c := New("ops.alert", "disk warm"); c == a {
		t.Fatalf("不同的输入得到相同 id: %q", c)
	}
	if d := New("ops.alertdisk", " full"); d == a {
		t.Fatalf("分隔符未生效: %q", d)
	}
}

func TestShort(t *testing.T) {
	if got := Short("abc"); got != "abc" {
		t.Fatalf("Short = %q, want %q", got, "abc")
	}
	if got := Short("0123456789"); got != "01234567" {
		t.Fatalf("Short = %q, want %q", got, "01234567")
	}
}

func TestSetDetectsDuplicates(t *testing.T) {
	s := NewSet(4)

	if s.Seen("a") {
		t.Fatal("首次 Seen(\"a\") = true, want false")
	}
	if !s.Seen("a") {
		t.Fatal("第二次 Seen(\"a\") = false, want true")
	}
	if got := s.Hits(); got != 1 {
		t.Fatalf("Hits() = %d, want 1", got)
	}
	if !s.Contains("a") {
		t.Fatal("Contains(\"a\") = false, want true")
	}
	if s.Contains("b") {
		t.Fatal("Contains(\"b\") = true, want false")
	}
}

func TestSetEvictsOldest(t *testing.T) {
	s := NewSet(2)
	s.Seen("a")
	s.Seen("b")
	s.Seen("c")

	if s.Contains("a") {
		t.Fatal("容量为 2 时最旧的 \"a\" 应被淘汰")
	}
	if !s.Contains("b") || !s.Contains("c") {
		t.Fatalf("Keys() = %v", s.Keys())
	}
	if got := s.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
	if got := s.Keys(); len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Fatalf("Keys() = %v", got)
	}
}

func TestJoin(t *testing.T) {
	if got := Join("ops", "alert", "1"); got != "ops/alert/1" {
		t.Fatalf("Join = %q, want %q", got, "ops/alert/1")
	}
}

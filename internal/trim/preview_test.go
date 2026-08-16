package trim

import "testing"

func TestPreviewShortEnough(t *testing.T) {
	if got := Preview("disk full", 32); got != "disk full" {
		t.Fatalf("Preview = %q, want %q", got, "disk full")
	}
}

func TestPreviewShortens(t *testing.T) {
	got := Preview("disk usage above threshold", 9)
	want := "disk usag" + Ellipsis
	if got != want {
		t.Fatalf("Preview = %q, want %q", got, want)
	}
}

func TestPreviewNonPositive(t *testing.T) {
	if got := Preview("anything", 0); got != "" {
		t.Fatalf("Preview(_, 0) = %q, want \"\"", got)
	}
	if got := Preview("anything", -2); got != "" {
		t.Fatalf("Preview(_, -2) = %q, want \"\"", got)
	}
}

func TestCollapse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  disk   full \n now ", "disk full now"},
		{"single", "single"},
		{"\t\n", ""},
		{" 磁盘  已满 ", "磁盘 已满"},
	}
	for _, c := range cases {
		if got := Collapse(c.in); got != c.want {
			t.Fatalf("Collapse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSummary(t *testing.T) {
	got := Summary("ops.alert", "disk   usage\nabove threshold", 9)
	want := "ops.alert: disk usag" + Ellipsis
	if got != want {
		t.Fatalf("Summary = %q, want %q", got, want)
	}
}

func TestRuneLen(t *testing.T) {
	if got := RuneLen("abc"); got != 3 {
		t.Fatalf("RuneLen(\"abc\") = %d, want 3", got)
	}
	if got := RuneLen("磁盘已满"); got != 4 {
		t.Fatalf("RuneLen(\"磁盘已满\") = %d, want 4", got)
	}
}

func TestPad(t *testing.T) {
	if got := Pad("ops", 6); got != "ops   " {
		t.Fatalf("Pad = %q, want %q", got, "ops   ")
	}
	if got := Pad("", 0); got != "" {
		t.Fatalf("Pad(_, 0) = %q, want \"\"", got)
	}
}

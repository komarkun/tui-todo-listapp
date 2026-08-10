package app

import "testing"

func TestCalculateLayout(t *testing.T) {
	cases := []struct {
		w, h int
		kind LayoutKind
	}{
		{160, 45, LayoutTable},
		{100, 30, LayoutTable},
		{70, 35, LayoutTable},
		{140, 15, LayoutTable},
		{70, 18, LayoutTable},
		{30, 10, LayoutCompact},
		{10, 3, LayoutTooSmall},
	}
	for _, c := range cases {
		l := CalculateLayout(c.w, c.h, false)
		if l.Kind != c.kind {
			t.Fatalf("%dx%d kind=%d want %d", c.w, c.h, l.Kind, c.kind)
		}
		if l.ContentWidth < 0 || l.ContentHeight < 0 || l.TodoWidth < 0 || l.DoneWidth < 0 {
			t.Fatalf("negative layout: %#v", l)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", 4); got != "abc…" {
		t.Fatalf("got %q", got)
	}
	if got := truncate("界界界", 5); got != "界界…" {
		t.Fatalf("got %q", got)
	}
}

package todo

import "testing"

func TestListOperations(t *testing.T) {
	var l List
	if _, _, ok := l.Add("  "); ok {
		t.Fatal("blank added")
	}
	l, selected, ok := l.Add(" first ")
	if !ok || selected != 0 || len(l) != 1 || l[0].Text != "first" {
		t.Fatalf("bad add: %#v %d %v", l, selected, ok)
	}
	l, ok = l.Toggle(0)
	if !ok || !l[0].Completed {
		t.Fatal("toggle failed")
	}
	l, selected, ok = l.Delete(0)
	if !ok || selected != -1 || len(l) != 0 {
		t.Fatalf("bad delete: %#v %d %v", l, selected, ok)
	}
	if _, _, ok := l.Delete(0); ok {
		t.Fatal("empty delete changed")
	}
}

func TestCountDone(t *testing.T) {
	var l List
	if l.CountDone() != 0 {
		t.Fatal("empty list not zero")
	}
	l, _, _ = l.Add("first")
	l, _, _ = l.Add("second")
	if l.CountDone() != 0 {
		t.Fatal("fresh todos counted as done")
	}
	l, _ = l.Toggle(0)
	if l.CountDone() != 1 {
		t.Fatalf("want 1 done, got %d", l.CountDone())
	}
	l, _ = l.Toggle(1)
	if l.CountDone() != 2 {
		t.Fatalf("want 2 done, got %d", l.CountDone())
	}
}

func TestNormalizeSelection(t *testing.T) {
	cases := []struct{ length, in, want int }{{0, 0, -1}, {2, -1, 0}, {2, 9, 1}, {2, 1, 1}}
	for _, c := range cases {
		if got := NormalizeSelection(c.length, c.in); got != c.want {
			t.Fatalf("NormalizeSelection(%d,%d)=%d want %d", c.length, c.in, got, c.want)
		}
	}
}

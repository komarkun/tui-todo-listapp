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

func TestNormalizeSelection(t *testing.T) {
	cases := []struct{ length, in, want int }{{0, 0, -1}, {2, -1, 0}, {2, 9, 1}, {2, 1, 1}}
	for _, c := range cases {
		if got := NormalizeSelection(c.length, c.in); got != c.want {
			t.Fatalf("NormalizeSelection(%d,%d)=%d want %d", c.length, c.in, got, c.want)
		}
	}
}

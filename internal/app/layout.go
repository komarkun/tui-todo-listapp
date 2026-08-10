package app

const (
	minWidth      = 18
	minHeight     = 5
	tableMinWidth = 44
	doneWidth     = 7
)

type LayoutKind uint8

const (
	LayoutTooSmall LayoutKind = iota
	LayoutCompact
	LayoutTable
)

type Layout struct {
	Kind          LayoutKind
	Width         int
	Height        int
	ContentWidth  int
	ContentHeight int
	TodoWidth     int
	DoneWidth     int
}

func CalculateLayout(width, height int, insert bool) Layout {
	l := Layout{Width: max(0, width), Height: max(0, height)}
	if width < minWidth || height < minHeight {
		l.Kind = LayoutTooSmall
		return l
	}
	fixed := 3
	if insert {
		fixed++
	}
	l.ContentWidth = max(0, width)
	l.ContentHeight = max(1, height-fixed)
	if width >= tableMinWidth {
		l.Kind = LayoutTable
		l.DoneWidth = doneWidth
		l.TodoWidth = max(1, width-doneWidth-3)
		return l
	}
	l.Kind = LayoutCompact
	l.TodoWidth = max(1, width-4)
	return l
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

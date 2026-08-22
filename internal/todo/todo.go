package todo

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

type Todo struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

type List []Todo

func New(text string) (Todo, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Todo{}, false
	}
	return Todo{ID: newID(), Text: text, CreatedAt: time.Now().UTC()}, true
}

func (l List) Add(text string) (List, int, bool) {
	t, ok := New(text)
	if !ok {
		return l, NormalizeSelection(len(l), -1), false
	}
	return append(l, t), len(l), true
}

func (l List) Toggle(i int) (List, bool) {
	if i < 0 || i >= len(l) {
		return l, false
	}
	l[i].Completed = !l[i].Completed
	return l, true
}

func (l List) Delete(i int) (List, int, bool) {
	if i < 0 || i >= len(l) {
		return l, NormalizeSelection(len(l), i), false
	}
	copy(l[i:], l[i+1:])
	l = l[:len(l)-1]
	return l, NormalizeSelection(len(l), i), true
}

func (l List) CountDone() int {
	n := 0
	for _, t := range l {
		if t.Completed {
			n++
		}
	}
	return n
}

func NormalizeSelection(length, selected int) int {
	if length <= 0 {
		return -1
	}
	if selected < 0 {
		return 0
	}
	if selected >= length {
		return length - 1
	}
	return selected
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b[:])
}

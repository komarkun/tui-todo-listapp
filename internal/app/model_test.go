package app

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"tui-todo-listapp/internal/todo"
)

type memStore struct{ todos []todo.Todo }

func (s *memStore) Load(context.Context) ([]todo.Todo, error) { return s.todos, nil }
func (s *memStore) Save(_ context.Context, todos []todo.Todo) error {
	s.todos = append([]todo.Todo(nil), todos...)
	return nil
}

func step(t *testing.T, m Model, key string) Model {
	t.Helper()
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	if key == "enter" {
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	}
	if key == "esc" {
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	}
	out, cmd := m.Update(msg)
	if cmd != nil {
		_ = cmd()
	}
	return out.(Model)
}

func TestModeTransitionsAndQInsert(t *testing.T) {
	m := New(&memStore{})
	if m.mode != ModeNormal {
		t.Fatal("not normal")
	}
	m = step(t, m, "a")
	if m.mode != ModeInsert || !m.input.Focused() {
		t.Fatal("not insert")
	}
	m = step(t, m, "q")
	m = step(t, m, " ")
	if m.input.Value() != "q " {
		t.Fatalf("insert text wrong: %q", m.input.Value())
	}
	m = step(t, m, "enter")
	if m.mode != ModeNormal || len(m.todos) != 1 || m.selected != 0 || m.input.Value() != "" {
		t.Fatalf("bad save: %#v", m)
	}
	m = step(t, m, "a")
	m = step(t, m, "esc")
	if m.mode != ModeNormal || m.input.Value() != "" || m.input.Focused() {
		t.Fatal("bad cancel")
	}
}

func TestNavigationToggleDeleteEmptySafe(t *testing.T) {
	m := New(&memStore{})
	for _, k := range []string{"j", "k", "enter", "d"} {
		m = step(t, m, k)
	}
	if m.selected != -1 || len(m.todos) != 0 {
		t.Fatal("empty changed")
	}
	m = step(t, m, "a")
	m.input.SetValue("one")
	m = step(t, m, "enter")
	m = step(t, m, " ")
	if !m.todos[0].Completed {
		t.Fatal("not toggled by space")
	}
	m = step(t, m, "enter")
	if m.todos[0].Completed {
		t.Fatal("not toggled by enter")
	}
	m = step(t, m, "d")
	if len(m.todos) != 0 || m.selected != -1 {
		t.Fatal("not deleted")
	}
}

func TestHelpToggle(t *testing.T) {
	m := New(&memStore{})
	if m.showHelp {
		t.Fatal("help starts open")
	}
	m = step(t, m, "?")
	if !m.showHelp {
		t.Fatal("help not opened")
	}
	m = step(t, m, "?")
	if m.showHelp {
		t.Fatal("help not closed")
	}
}

func TestFooterAndInputStayBottom(t *testing.T) {
	m := New(&memStore{})
	m.width, m.height = 40, 10
	lines := strings.Split(m.View(), "\n")
	if !strings.Contains(lines[len(lines)-1], "? help") {
		t.Fatalf("footer not bottom: %q", lines[len(lines)-1])
	}
	m = step(t, m, "a")
	lines = strings.Split(m.View(), "\n")
	if !strings.Contains(lines[len(lines)-2], "Add todo:") || !strings.Contains(lines[len(lines)-1], "enter save") {
		t.Fatalf("insert bottom wrong: %#v", lines[len(lines)-2:])
	}
}

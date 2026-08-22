package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"tui-todo-listapp/internal/storage"
	"tui-todo-listapp/internal/theme"
	"tui-todo-listapp/internal/todo"
)

type todosLoadedMsg struct {
	todos []todo.Todo
	err   error
}

type todosSavedMsg struct{ err error }

type Model struct {
	mode     Mode
	todos    todo.List
	selected int
	scroll   int
	width    int
	height   int
	input    textinput.Model
	store    storage.Store
	status   string
	showHelp bool
}

func New(store storage.Store) Model {
	in := textinput.New()
	in.Prompt = "Add todo: "
	in.CharLimit = 500
	in.Blur()
	return Model{mode: ModeNormal, selected: -1, input: in, store: store}
}

func (m Model) Init() tea.Cmd { return m.load }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(1, msg.Width-len(m.input.Prompt))
		m.keepVisible()
		return m, nil
	case todosLoadedMsg:
		if msg.err != nil {
			m.status = "load: " + msg.err.Error()
			return m, nil
		}
		m.todos = msg.todos
		m.selected = todo.NormalizeSelection(len(m.todos), m.selected)
		return m, nil
	case todosSavedMsg:
		if msg.err != nil {
			m.status = "save: " + msg.err.Error()
		} else {
			m.status = ""
		}
		return m, nil
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		if m.mode == ModeInsert {
			return m.updateInsert(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
	case "a":
		m.mode = ModeInsert
		m.input.SetValue("")
		m.input.Focus()
	case "j", "down":
		m.selected = todo.NormalizeSelection(len(m.todos), m.selected+1)
		m.keepVisible()
	case "k", "up":
		m.selected = todo.NormalizeSelection(len(m.todos), m.selected-1)
		m.keepVisible()
	case "enter", " ":
		var changed bool
		m.todos, changed = m.todos.Toggle(m.selected)
		if changed {
			return m, m.save
		}
	case "d":
		var changed bool
		m.todos, m.selected, changed = m.todos.Delete(m.selected)
		m.keepVisible()
		if changed {
			return m, m.save
		}
	}
	return m, nil
}

func (m Model) updateInsert(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		m.input.SetValue("")
		m.input.Blur()
		return m, nil
	case "enter":
		var ok bool
		m.todos, m.selected, ok = m.todos.Add(m.input.Value())
		if !ok {
			m.status = "todo text required"
			return m, nil
		}
		m.mode = ModeNormal
		m.input.SetValue("")
		m.input.Blur()
		m.keepVisible()
		return m, m.save
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	l := CalculateLayout(m.width, m.height, m.mode == ModeInsert)
	if l.Kind == LayoutTooSmall {
		return "Terminal too small\nResize pane to continue"
	}
	parts := []string{m.header(l), m.content(l)}
	if m.mode == ModeInsert {
		parts = append(parts, theme.Input.Width(l.Width).Render(m.input.View()))
	}
	parts = append(parts, m.footer(l))
	return theme.BaseStyle.Width(l.Width).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (m Model) header(l Layout) string {
	badge := theme.NormalBadge.Render("NORMAL")
	if m.mode == ModeInsert {
		badge = theme.InsertBadge.Render("INSERT")
	}
	name := "◆ TUI Todo"
	if l.Width >= 32 {
		name = "TASKS  " + name
	}
	left := theme.Header.Render(" " + name)

	stats := ""
	if total := len(m.todos); total > 0 {
		done := m.todos.CountDone()
		text := fmt.Sprintf("%d/%d done", done, total)
		if lipgloss.Width(left)+lipgloss.Width(text)+lipgloss.Width(badge)+6 <= l.Width {
			stats = theme.StatsBadge.Render(text)
		}
	}

	used := lipgloss.Width(left) + lipgloss.Width(stats) + lipgloss.Width(badge)
	gap := theme.Header.Render(strings.Repeat(" ", max(1, l.Width-used)))
	line := left + stats + gap + badge
	if lipgloss.Width(line) > l.Width {
		return theme.Header.Width(l.Width).Render(name)
	}
	return line
}

func (m Model) content(l Layout) string {
	rows := []string{}
	if len(m.todos) == 0 {
		if l.Width < 28 || l.ContentHeight < 3 {
			line := truncate("Empty list — press a to add", l.Width)
			rows = append(rows, theme.BaseStyle.Width(l.Width).Render(line))
		} else {
			for range max(0, (l.ContentHeight-3)/2) {
				rows = append(rows, "")
			}
			icon := theme.Muted.Render(lipgloss.PlaceHorizontal(l.Width, lipgloss.Center, "◇"))
			title := theme.EmptyTitle.Render(lipgloss.PlaceHorizontal(l.Width, lipgloss.Center, "Empty list"))
			hint := theme.Muted.Render(lipgloss.PlaceHorizontal(l.Width, lipgloss.Center, "Press a to add"))
			rows = append(rows, icon, title, hint)
		}
		return padLines(rows, l.ContentHeight, l.Width)
	}
	m.keepVisible()
	if l.Kind == LayoutTable {
		rows = append(rows, theme.Column.Width(l.Width).Render(fmt.Sprintf("  %-*s %*s", l.TodoWidth, "List", l.DoneWidth, "Done?")))
	}
	end := min(len(m.todos), m.scroll+l.ContentHeight-len(rows))
	for i := m.scroll; i < end; i++ {
		rows = append(rows, m.row(l, i))
	}
	return padLines(rows, l.ContentHeight, l.Width)
}

func padLines(rows []string, height int, width int) string {
	for len(rows) < height {
		rows = append(rows, theme.BaseStyle.Width(width).Render(""))
	}
	if len(rows) > height {
		rows = rows[:height]
	}
	return strings.Join(rows, "\n")
}

func (m Model) row(l Layout, i int) string {
	t := m.todos[i]
	mark := " "
	if i == m.selected {
		mark = "›"
	}
	doneGlyph := "○"
	doneStyle := theme.Open
	if t.Completed {
		doneGlyph = "✓"
		doneStyle = theme.Done
	}
	if l.Kind == LayoutTable {
		prefix := fmt.Sprintf("%s %-*s ", mark, l.TodoWidth, truncate(t.Text, l.TodoWidth))
		doneCol := strings.Repeat(" ", max(0, l.DoneWidth-1)) + doneStyle.Render(doneGlyph)
		line := prefix + doneCol
		switch {
		case i == m.selected:
			return theme.Selected.Width(l.Width).Render(line)
		case t.Completed:
			return theme.Faint.Width(l.Width).Render(line)
		default:
			return theme.BaseStyle.Width(l.Width).Render(line)
		}
	}
	line := fmt.Sprintf("%s %s %s", mark, doneGlyph, truncate(t.Text, l.TodoWidth))
	switch {
	case i == m.selected:
		return theme.Selected.Width(l.Width).Render(line)
	case t.Completed:
		return theme.Faint.Width(l.Width).Render(truncate(line, l.Width))
	default:
		return truncate(line, l.Width)
	}
}

// hintPair is one "key description" phrase in the footer help. Key and
// description are rendered together as a single styled, contiguous string so
// truncation and substring checks never split across an ANSI escape.
type hintPair struct {
	style lipgloss.Style
	text  string
}

func joinHints(pairs []hintPair) string {
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p.style.Render(p.text)
	}
	return strings.Join(parts, theme.HintSep.Render(" · "))
}

// fitHints tries each tier (widest/most-informative first) and returns the
// first one that fits in width. Tiers are dropped whole, never sliced, so a
// colored ANSI segment is never cut mid-escape-sequence.
func fitHints(width int, tiers ...[]hintPair) string {
	for _, pairs := range tiers {
		s := joinHints(pairs)
		if lipgloss.Width(s) <= width {
			return s
		}
	}
	return theme.HintNeutral.Render("? help")
}

func (m Model) footer(l Layout) string {
	var hint string
	switch {
	case m.status != "" && l.Width > 20:
		hint = theme.Error.Render(truncate("✕ "+m.status, l.Width))
	case m.mode == ModeInsert:
		hint = fitHints(l.Width,
			[]hintPair{
				{theme.HintFocus, "enter save"},
				{theme.HintNeutral, "esc cancel"},
				{theme.HintDanger, "ctrl+c quit"},
			},
			[]hintPair{
				{theme.HintFocus, "enter save"},
				{theme.HintNeutral, "esc cancel"},
			},
			[]hintPair{{theme.HintFocus, "enter save"}},
		)
	case !m.showHelp:
		hint = theme.HintNeutral.Render("? help")
	default:
		hint = fitHints(l.Width,
			[]hintPair{
				{theme.HintNeutral, "? hide"},
				{theme.HintPositive, "a add"},
				{theme.HintNav, "↑/k up"},
				{theme.HintNav, "↓/j down"},
				{theme.HintFocus, "space/enter toggle"},
				{theme.HintDanger, "d delete"},
				{theme.HintNeutral, "q quit"},
			},
			[]hintPair{
				{theme.HintNeutral, "? hide"},
				{theme.HintPositive, "a add"},
				{theme.HintFocus, "space toggle"},
				{theme.HintDanger, "d del"},
				{theme.HintNeutral, "q quit"},
			},
		)
	}
	return theme.Panel.Width(l.Width).Render(hint)
}

func (m *Model) keepVisible() {
	m.selected = todo.NormalizeSelection(len(m.todos), m.selected)
	visible := CalculateLayout(m.width, m.height, m.mode == ModeInsert).ContentHeight
	if visible < 1 {
		visible = 1
	}
	if m.selected < 0 {
		m.scroll = 0
		return
	}
	if m.selected < m.scroll {
		m.scroll = m.selected
	}
	if m.selected >= m.scroll+visible {
		m.scroll = m.selected - visible + 1
	}
	m.scroll = max(0, min(m.scroll, max(0, len(m.todos)-visible)))
}

func (m Model) load() tea.Msg {
	todos, err := m.store.Load(context.Background())
	return todosLoadedMsg{todos: todos, err: err}
}

func (m Model) save() tea.Msg { return todosSavedMsg{err: m.store.Save(context.Background(), m.todos)} }

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

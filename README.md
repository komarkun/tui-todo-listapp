# TUI Todo

A keyboard-first terminal todo application built with Go, Bubble Tea, Bubbles, and Lip Gloss. The interface uses the Catppuccin Mocha palette and adapts to full-screen terminals and tmux panes without targeting a fixed terminal resolution.

## Documentation

- `PRD.md` — product requirements and acceptance criteria
- `DESIGN.md` — UI, interaction, responsive-layout, and theme specification
- `ARCHITECTURE.md` — proposed package structure and state ownership
- `IMPLEMENTATION_PLAN.md` — safe implementation sequence for an AI coding agent
- `TASKS.md` — implementation checklist
- `AGENTS.md` — mandatory instructions for AI agents
- `docs/keybindings.md` — authoritative key map
- `docs/state-machine.md` — mode transitions
- `design/tui-todo-listapp.drawio` — original design source
- `OPENCODE_PROMPT.md` — all-in-one implementation prompt

## Core behavior

The app starts in **Normal mode**.

- `a` enters Insert mode.
- `Enter` or `Space` toggles the selected todo in Normal mode.
- `Enter` creates a todo in Insert mode.
- `Esc` cancels Insert mode and clears unsaved input.
- `d` deletes the selected todo in Normal mode.
- `?` toggles expanded footer help.
- `q` or `Ctrl+C` quits from Normal mode.

When the todo collection is empty, the content area displays:

```text
Empty list
Press a to add
```

The footer stays pinned to the bottom. In Insert mode, the text input stays directly above the footer.

## Persistence

Todos are saved after add, toggle, and delete operations.

Default path:

```text
$XDG_CONFIG_HOME/tui-todo-listapp/todos.json
```

Typical Linux path:

```text
~/.config/tui-todo-listapp/todos.json
```

Closing and reopening the app reloads todos from this JSON file. A missing file starts with an empty list.

## Suggested stack

- Go 1.25
- `github.com/charmbracelet/bubbletea`
- `github.com/charmbracelet/bubbles`
- `github.com/charmbracelet/lipgloss`
- Catppuccin Mocha color tokens

The implementation agent must verify current compatible dependency versions before editing `go.mod`.

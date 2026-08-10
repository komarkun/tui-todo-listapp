# Product Requirements Document: TUI Todo

## 1. Product summary

TUI Todo is a lightweight, keyboard-first todo manager for the terminal. It is designed for daily use in a normal full-screen terminal and inside tmux panes created through vertical, horizontal, and 2×2 splits.

The application uses modal interaction inspired by terminal editors:

- **Normal mode** for navigation and todo actions
- **Insert mode** for entering a new todo

## 2. Product vision

Provide a fast and visually polished todo workflow that feels native to the terminal, remains usable at varying terminal dimensions, and avoids unnecessary interaction complexity.

## 3. Target users

- Developers and DevOps engineers who spend most of their time in a terminal
- tmux users
- Users who prefer keyboard-driven applications
- Users who want a small local todo utility without a browser or desktop GUI

## 4. Goals

1. Start quickly and open directly in Normal mode.
2. Make the primary workflow usable without a mouse.
3. Support adding, navigating, completing, and deleting todos.
4. Render correctly in full-screen terminals and tmux splits.
5. Use a consistent Catppuccin Mocha visual system.
6. Fail safely on empty collections and small terminal dimensions.
7. Keep the codebase simple, testable, and extensible.

## 5. MVP scope

### 5.1 Todo data

Each todo contains at minimum:

- Stable internal identifier
- Text/title
- Completion state

Optional timestamps may be stored internally but are not required in the initial UI.

### 5.2 Normal mode

Normal mode is active when the application starts.

Capabilities:

- Move selection between visible todos
- Toggle the selected todo's completion state
- Enter Insert mode
- Delete the selected todo
- Quit the application

Required bindings:

- `j` or `Down`: select the next todo
- `k` or `Up`: select the previous todo
- `a`: enter Insert mode
- `Enter` or `Space`: toggle completion for the selected todo
- `d`: delete the selected todo
- `?`: toggle expanded help footer
- `q`: quit
- `Ctrl+C`: quit

When the collection is empty, navigation, toggle, and delete actions must be safe no-ops.

### 5.3 Insert mode

Insert mode captures the new todo text.

Required behavior:

- Typing edits the input normally.
- `Enter` creates a todo only when the trimmed input is not empty.
- After successful creation, clear the input, select the new todo, and return to Normal mode.
- `Esc` cancels insertion, clears all unsaved input, and returns to Normal mode.
- `Ctrl+C` may quit immediately.
- The `q` key must be treated as text in Insert mode, not as a quit command.

### 5.4 Empty state

If no todos exist, the central content area must display:

```text
Empty list
Press a to add
```

The empty state should be visually centered when space permits. It must remain readable in small panes.

### 5.5 Todo list presentation

In wide and medium layouts, todos are displayed as a table/grid with:

- Main `List` column
- Compact `Done?` column

The layout must be dynamic:

- The text column consumes remaining width.
- The completion column remains compact.
- Long text is truncated safely with an ellipsis.
- Rows never overflow into adjacent terminal lines unintentionally.
- The selected todo remains visible during navigation.

For narrow layouts, completion status may be rendered inline before the todo text instead of using a separate column.

### 5.6 Responsive behavior

The application must not assume a fixed terminal width or height.

It must respond to `tea.WindowSizeMsg` and recalculate:

- Header width
- Content/table width
- Visible row count
- Input/footer width
- Compact versus table presentation

The app must support:

- Full-screen terminal on a 1080p laptop
- tmux vertical split
- tmux horizontal split
- tmux 2×2 four-pane layout

When space becomes constrained, lower-priority UI elements should simplify or disappear before primary controls become unusable.

### 5.7 Visual theme

The default and required theme is Catppuccin Mocha.

Theme requirements:

- Centralize colors as named tokens.
- Avoid scattered raw hexadecimal values.
- Clearly differentiate Normal and Insert modes.
- Clearly differentiate selected, completed, and incomplete rows.
- Maintain sufficient contrast for readable text.

### 5.8 Help and status information

A compact footer should communicate relevant commands for the active mode. In Normal mode, the footer defaults to `? help` and expands/collapses with `?`. The footer remains pinned to the bottom in usable terminal sizes; Insert-mode input remains directly above it.

Normal example:

```text
? hide  a add  space/enter toggle  d delete  q quit
```

Insert example:

```text
enter save  esc cancel
```

The footer may collapse to fewer hints in narrow panes.

## 6. Persistence

Persistence is recommended for the MVP unless the implementation agent finds a strong technical reason to stage it immediately after the core interaction milestone.

Recommended requirements:

- Save locally as JSON at `$XDG_CONFIG_HOME/tui-todo-listapp/todos.json`, usually `~/.config/tui-todo-listapp/todos.json`.
- Use an atomic write strategy.
- Do not corrupt the existing file when a write fails.
- Loading a missing file results in an empty collection.
- Loading malformed data produces a visible but non-destructive error.

The exact storage format should remain simple, such as JSON.

## 7. Non-goals for MVP

- Cloud synchronization
- Multi-user collaboration
- Browser or desktop GUI
- Mouse-first interaction
- Tags, projects, due dates, reminders, recurrence, or priorities
- Plugin system
- Complex configuration language
- Multiple themes

These may be considered after the MVP is stable.

## 8. Quality requirements

- No panic during normal interaction.
- No out-of-range selection when todos are removed.
- No negative dimensions passed to renderers.
- No uncontrolled horizontal overflow.
- No fixed layout tied to one laptop terminal size.
- Deterministic state transitions.
- Business logic should be testable without launching a real terminal.
- `go test ./...`, formatting, and static checks must pass before commit.

## 9. Acceptance criteria

The MVP is complete when:

1. The application starts in Normal mode.
2. An empty collection shows the required empty-state message.
3. `a` opens Insert mode and focuses the input.
4. `Enter` in Insert mode saves valid text and returns to Normal mode.
5. `Esc` in Insert mode discards unsaved text.
6. `j`/`k` and arrow keys navigate safely.
7. `Enter` in Normal mode toggles completion.
8. `d` deletes the selected todo safely.
9. `q` and `Ctrl+C` quit from Normal mode.
10. The interface adapts when the terminal or tmux pane is resized.
11. Catppuccin Mocha is used consistently.
12. Tests cover mode transitions and todo operations.
13. Documentation and Makefile targets are accurate.

# Architecture

## 1. Architectural goals

- Keep Bubble Tea state transitions explicit.
- Separate domain logic from terminal rendering.
- Keep persistence replaceable.
- Avoid global mutable state.
- Make resize behavior deterministic and testable.
- Keep the MVP small enough to understand quickly.

## 2. Recommended package structure

```text
.
├── cmd/
│   └── tui-todo/
│       └── main.go
├── internal/
│   ├── app/
│   │   ├── model.go
│   │   ├── update.go
│   │   ├── view.go
│   │   ├── keys.go
│   │   └── layout.go
│   ├── todo/
│   │   ├── todo.go
│   │   └── service.go
│   ├── storage/
│   │   ├── storage.go
│   │   └── json.go
│   └── theme/
│       ├── catppuccin.go
│       └── styles.go
├── design/
├── docs/
├── AGENTS.md
├── PRD.md
├── DESIGN.md
├── ARCHITECTURE.md
├── IMPLEMENTATION_PLAN.md
├── TASKS.md
├── Makefile
├── go.mod
└── README.md
```

Do not create packages merely to match this diagram. Prefer fewer packages if the resulting boundaries remain clear.

## 3. Domain model

Example:

```go
type Todo struct {
    ID        string    `json:"id"`
    Text      string    `json:"text"`
    Completed bool      `json:"completed"`
    CreatedAt time.Time `json:"created_at"`
}
```

Required invariants:

- ID is stable and unique.
- Text is trimmed and non-empty.
- Completion changes do not alter identity.

## 4. Application model

The root Bubble Tea model owns:

- Active mode
- Todo collection
- Selected index or stable selected ID
- Window width and height
- Input component
- Scroll/viewport state
- Key map/help model
- Error/status message
- Storage dependency or persistence commands

Suggested mode type:

```go
type Mode uint8

const (
    ModeNormal Mode = iota
    ModeInsert
)
```

Avoid using arbitrary mode strings for control flow.

## 5. Update flow

Top-level update order:

1. Handle global messages such as resize and `Ctrl+C`.
2. Route keyboard input based on active mode.
3. Update the focused Bubbles component.
4. Apply domain operation.
5. Clamp selection and scrolling.
6. Return persistence command when state changed.

`Update` should mutate application state. `View` should render current state and must not perform writes or domain mutations.

## 6. Commands and messages

Persistence should be modeled through Bubble Tea commands/messages rather than blocking rendering where practical.

Example messages:

```go
type todosLoadedMsg struct {
    Todos []todo.Todo
    Err   error
}

type todosSavedMsg struct {
    Err error
}
```

For a tiny local JSON file, synchronous operations may be acceptable initially, but errors must still be represented in application state and tested.

## 7. Selection rules

Selection invariants:

- Empty collection: no selection (`-1` or equivalent).
- Non-empty collection: selected item is valid.
- After adding: select the new item.
- After deleting: select the nearest valid item.
- Resize must not change the logical selection.
- Scrolling changes what is visible, not which item is selected.

Prefer a helper such as `normalizeSelection()` and test it thoroughly.

## 8. Layout engine

Create a small layout calculation function that accepts terminal width and height and returns safe dimensions and a layout kind.

Example:

```go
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
```

The calculation must clamp every derived dimension to zero or greater. Keep breakpoint values centralized.

## 9. Rendering

Use Lip Gloss to compose:

- Header
- Optional column header
- Visible todo rows
- Empty state
- Input/footer

Manual row rendering is preferred over the Bubbles table if it provides simpler responsive behavior. The agent may choose the table component only after confirming it supports all design requirements without brittle workarounds.

### ANSI safety rule

`truncate()` (in `internal/app/text.go`) is a Unicode-width-aware truncator that knows nothing about ANSI escape sequences. Every byte of a `\x1b[38;2;r;g;bm`-style color code is itself printable ASCII to `go-runewidth`, so calling `truncate()` on a string that already contains embedded Lip Gloss styling can slice a color code in half and leave a dangling, unterminated escape sequence on screen — this was caught during the header/footer color polish and is easy to reintroduce.

The rules that keep this safe:

- If a piece of content must be styled *and* is at risk of overflowing available width, decide up front whether to (a) truncate the plain text first and style the whole result afterward (`truncate()` then one `Style.Render()` — safe, used for the status/error line), or (b) build several complete, whole "tiers" of pre-styled content ordered from most to least informative, measure each with `lipgloss.Width()` (which *is* ANSI-aware), and pick the first one that fits — never slice a styled string mid-way (used for the footer help tiers in `footer()`/`fitHints()`).
- A pre-styled inner segment (its own `Style.Render()` call) is only safe to nest inside another string that gets wrapped by an outer style if it is the **last** thing in that string — Lip Gloss does not re-emit the outer style's codes after an inner reset, so anything after a nested reset silently loses the outer background/foreground. The colored `Done?` glyph in table rows relies on being the trailing segment of the row for exactly this reason.
- `Style.Width(n)` pads content shorter than `n`, but **wraps** (not truncates) content wider than `n`, turning what looks like an overflow guard into an unexpected second line. Don't rely on `.Width()` alone to cap length; pre-size the content instead.
- Every rendered line — including blank filler lines and the empty-state block — should carry its own background via a `Style.Render()` call rather than relying on an outer/earlier line's style to "bleed through," since each independent `Render()` call is self-terminating (opens and resets its own colors) and lines are joined, not nested.

## 10. Persistence interface

Example:

```go
type Store interface {
    Load(context.Context) ([]todo.Todo, error)
    Save(context.Context, []todo.Todo) error
}
```

JSON-store requirements:

- Store data at `$XDG_CONFIG_HOME/tui-todo-listapp/todos.json`, usually `~/.config/tui-todo-listapp/todos.json`.
- Create parent directories safely.
- Write a temporary file in the same filesystem.
- Sync/close as appropriate.
- Rename atomically where supported.
- Preserve the prior valid file if saving fails.

## 11. Testing strategy

### Unit tests

- Mode transitions
- Empty-input rejection
- Add/toggle/delete operations
- Selection normalization
- Key behavior differs by mode
- Layout calculation across representative sizes
- Text truncation
- Storage load/save and malformed data

### Model tests

Send Bubble Tea messages directly into `Update` and assert resulting model state.

Representative sizes should include:

- Wide: `160×45`
- Medium: `100×30`
- Vertical tmux pane: `70×35`
- Horizontal tmux pane: `140×15`
- Four-pane: `70×18`
- Too small: deliberately constrained dimensions

These are test cases, not fixed production targets.

## 12. Error handling

- Storage errors are displayed non-destructively.
- Invalid actions on empty state are safe no-ops.
- Avoid panic for malformed terminal dimensions.
- Main returns or logs a useful error if Bubble Tea fails to start.
- Do not expose stack traces in the regular UI.

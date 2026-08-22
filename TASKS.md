# Tasks

## Repository preparation

- [x] Inspect existing files and `git status`
- [x] Read all specification documents
- [x] Inspect `design/tui-todo-listapp.drawio`
- [x] Use Graphify when available
- [x] Verify Charm APIs using Context7 or official docs
- [x] Create a feature branch (`feat/stunning-ui-catppuccin-polish`)

## Foundation

- [x] Initialize or validate `go.mod`
- [x] Add Bubble Tea, Bubbles, and Lip Gloss
- [x] Create executable entry point
- [x] Create root model
- [x] Add Makefile
- [x] Implement clean quit behavior

## Domain

- [x] Define Todo model
- [x] Implement add operation
- [x] Implement completion toggle
- [x] Implement delete operation
- [x] Implement selection normalization
- [x] Add domain tests

## Modes and input

- [x] Define Normal and Insert modes
- [x] Start in Normal mode
- [x] Add text input component
- [x] Implement `a` to enter Insert mode
- [x] Implement Insert-mode save with `Enter`
- [x] Implement Insert-mode cancel with `Esc`
- [x] Clear input after save or cancel
- [x] Reject empty input
- [x] Ensure `q` is typable in Insert mode
- [x] Add mode-transition tests

## Navigation

- [x] Implement `j` and Down navigation
- [x] Implement `k` and Up navigation
- [x] Keep selected todo visible
- [x] Make navigation safe for an empty list
- [x] Add navigation tests

## Responsive UI

- [x] Handle `tea.WindowSizeMsg`
- [x] Implement safe layout calculator
- [x] Implement wide/medium table layout
- [x] Implement narrow inline-status layout
- [x] Implement short-height behavior
- [x] Implement terminal-too-small state
- [x] Add Unicode-width-safe truncation
- [x] Add layout tests

## Styling

- [x] Centralize Catppuccin Mocha tokens
- [x] Style header and mode badge
- [x] Style selected row
- [x] Style completed and incomplete states
- [x] Add non-color selection indicator
- [x] Add mode-aware footer hints
- [x] Review against DESIGN.md and draw.io source

## Empty state

- [x] Display `Empty list`
- [x] Display `Press a to add`
- [x] Center when space permits
- [x] Provide compact rendering

## Persistence

- [x] Define storage interface
- [x] Implement JSON store
- [x] Resolve user data path
- [x] Load at startup
- [x] Save after changes
- [x] Use atomic writes
- [x] Handle missing file
- [x] Handle malformed file
- [x] Add persistence tests

## Validation

- [x] Run formatting
- [x] Run all tests
- [x] Run `go vet ./...`
- [x] Run `make check`
- [x] Build binary
- [x] Manually test all keybindings
- [x] Validate full-screen layout
- [x] Validate vertical tmux split
- [x] Validate horizontal tmux split
- [x] Validate 2×2 tmux split
- [x] Check `git diff` for unrelated changes
- [x] Update documentation
- [x] Commit professionally
- [x] Leave branch unpushed for the user

## Visual polish (post-MVP)

- [x] Add live `n/total done` counter badge to the header
- [x] Color the completion glyph (Green `✓` / Sky `○`) in table layout
- [x] Dim (faint) completed, unselected rows in both table and compact layouts
- [x] Add a muted `◇` accent above the wide empty-state message
- [x] Fix empty-state and blank filler rows falling back to the terminal's default background instead of the app's Crust background
- [x] Recolor the `?` expanded help into semantic categories (meta / create / navigate / focus / destructive) with width-based whole-segment tiers instead of character truncation, so colored footer text can never be cut mid-escape-sequence
- [x] Add `CountDone()` to `todo.List` with tests
- [x] Restyle the Makefile with Catppuccin-colored, informative output and a `help` target
- [x] Rewrite `README.md` for a public audience; update `DESIGN.md` to document the above
- [x] Verify rendering with forced true-color output (no malformed ANSI sequences) and manually in tmux at vertical/horizontal/2×2 split dimensions

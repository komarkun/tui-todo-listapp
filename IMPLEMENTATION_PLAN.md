# Implementation Plan

Implement incrementally. Complete validation for each milestone before moving to the next.

## Milestone 0: Repository assessment

1. Inspect existing files and Git status.
2. Read all project documentation.
3. Inspect the draw.io design.
4. Use Graphify if available.
5. Verify current Bubble Tea, Bubbles, and Lip Gloss APIs through Context7 or official documentation.
6. Create a new feature branch.
7. Record assumptions without overwriting existing project decisions.

Exit criteria:

- Existing repository state is understood.
- No unrelated changes were modified.
- Feature branch is active.

## Milestone 1: Project foundation

1. Initialize or validate `go.mod`.
2. Create the executable entry point.
3. Add the minimum Charm dependencies.
4. Create the root Bubble Tea model.
5. Implement startup and clean quit handling.
6. Add and validate Makefile targets.

Exit criteria:

- App starts and exits using `q` and `Ctrl+C` in Normal mode.
- Build, format, and tests pass.

## Milestone 2: Domain model and core operations

1. Define `Todo` and collection operations.
2. Implement add, toggle, and delete logic independently from rendering.
3. Implement selection normalization.
4. Add unit tests for empty, one-item, and multi-item collections.

Exit criteria:

- Domain operations are fully unit tested.
- Empty-state operations do not panic.

## Milestone 3: Modal interaction

1. Define typed Normal and Insert modes.
2. Add Bubbles text input.
3. Implement `a`, `Enter`, and `Esc` transitions.
4. Ensure `q` is text in Insert mode.
5. Clear input after save and cancel.
6. Reject empty/whitespace-only todos.
7. Add model-level tests by sending key messages to `Update`.

Exit criteria:

- All state-machine transitions match `docs/state-machine.md`.

## Milestone 4: Responsive UI

1. Add `tea.WindowSizeMsg` handling.
2. Implement centralized safe layout calculation.
3. Render Catppuccin-themed header and mode badge.
4. Render dynamic table layout.
5. Render compact inline-status layout.
6. Render empty state.
7. Keep selection visible with scrolling.
8. Add width-aware truncation.
9. Add tests for representative dimensions.

Exit criteria:

- Full-screen and tmux-oriented dimensions render without panic or overflow.
- Essential controls remain visible in compact mode.

## Milestone 5: Help and polish

1. Add mode-aware footer hints.
2. Improve selected/completed styling.
3. Add non-color selection marker.
4. Handle terminal-too-small state.
5. Review the implementation against the draw.io design and DESIGN.md.

Exit criteria:

- Visual hierarchy is consistent and readable.
- Key hints match actual behavior.

## Milestone 6: Persistence

1. Implement a storage interface.
2. Implement local JSON storage.
3. Resolve the platform-appropriate data path.
4. Load at startup.
5. Save after state-changing operations.
6. Use an atomic write strategy.
7. Display storage failures without losing in-memory work.
8. Add storage tests using temporary directories.

Exit criteria:

- Todos survive restart.
- Missing and malformed files are handled safely.

## Milestone 7: Final validation

1. Run `make fmt`.
2. Run `make test`.
3. Run `make vet`.
4. Run `make check`.
5. Build the binary.
6. Manually test all keybindings.
7. Test resizing and representative tmux-like dimensions.
8. Review `git diff` for unrelated changes.
9. Update README and TASKS.
10. Commit with a professional message only after all checks pass.
11. Do not push.

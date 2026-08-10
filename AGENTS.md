# AGENTS.md

## Purpose

This file defines mandatory instructions for any AI coding agent working in this repository. Follow these rules before editing code, documentation, configuration, or Git history.

## 1. Read the project context first

Before implementation, read at minimum:

1. `PRD.md`
2. `DESIGN.md`
3. `ARCHITECTURE.md`
4. `IMPLEMENTATION_PLAN.md`
5. `TASKS.md`
6. `docs/keybindings.md`
7. `docs/state-machine.md`
8. `design/tui-todo-listapp.drawio` when the environment can inspect it

Do not infer requirements from one file while ignoring conflicting or more specific instructions in another. When ambiguity remains, prioritize the PRD for product behavior and DESIGN.md for UI behavior.

## 2. Preserve working code

- Inspect the existing repository before editing.
- Do not rewrite working code without a concrete reason.
- Prefer small, reviewable changes.
- Do not delete user work or unrelated files.
- Never run destructive cleanup commands such as `git reset --hard`, `git clean -fd`, or broad file deletion unless explicitly requested.
- Check `git status` before and after changes.

## 3. Git workflow

- Never implement directly on `main` or `master`.
- Create a dedicated feature branch before code changes, for example:

```text
feat/tui-todo-mvp
```

- Do not overwrite or discard unrelated dirty changes.
- Commit only after tests, formatting, and checks pass.
- Use professional Conventional Commit-style messages when appropriate, for example:

```text
feat(todo): implement normal and insert modes
```

- Do not push any branch. The user controls remote pushes.
- Do not amend or rebase user commits unless explicitly requested.

## 4. Graphify workflow

If Graphify is installed or Graphify instructions/skills are available, use it before broad code exploration.

- Treat `graphify-out/` as generated knowledge-graph data.
- If `graphify-out/graph.json` exists, use `graphify query` for codebase questions before relying only on text search.
- Use `graphify path` or `graphify explain` when dependency or execution-flow analysis is needed.
- Dirty generated files under `graphify-out/` must not block using the graph.
- Do not commit generated Graphify output unless the repository policy explicitly requires it.

## 5. Documentation lookup

Use Context7 or official upstream documentation to verify current APIs for:

- Bubble Tea
- Bubbles
- Lip Gloss
- Go standard library behavior

Do not rely on guessed APIs or outdated examples. Prefer official Charmbracelet repositories and documentation. Confirm dependency compatibility before changing `go.mod`.

## 6. Required technology

- Go 1.25, unless the existing `go.mod` defines a compatible intentional version that should be preserved
- Bubble Tea as the TUI framework
- Bubbles for reusable terminal components where they improve correctness
- Lip Gloss for visual styling and layout
- Catppuccin Mocha as the mandatory visual palette

Do not introduce an alternative TUI framework.

## 7. Bubble Tea engineering rules

- Keep business logic separate from `View()`.
- `View()` must be side-effect free.
- Use typed modes, messages, and domain data.
- Route input according to the active mode.
- Treat `tea.WindowSizeMsg` as the source of current terminal dimensions.
- Never assume a fixed width or height.
- Never allow negative derived dimensions.
- Avoid global mutable state.
- Keep component ownership clear.
- Use `tea.Cmd` for asynchronous work where appropriate.
- Ensure `q` quits only in Normal mode; it must remain typable in Insert mode.
- `Ctrl+C` may quit globally.

## 8. UI and UX rules

- Use Catppuccin Mocha tokens from one centralized theme definition.
- Do not scatter raw color values through rendering code.
- Support full-screen terminals and tmux vertical, horizontal, and 2×2 splits.
- Keep essential actions available when the layout becomes compact.
- Collapse low-priority hints and decoration before primary content.
- Keep selection visible while navigating.
- Use Unicode display-width-aware truncation.
- Do not rely on color alone for selection or completion state.
- Do not add mouse interaction during the MVP.
- Do not add animation unless it has a functional purpose.

## 9. Functional behavior

The required modes and controls are authoritative in `docs/keybindings.md`.

Critical constraints:

- Start in Normal mode.
- Empty state displays `Empty list` and `Press a to add`.
- `a` opens Insert mode.
- `Enter` in Normal mode toggles completion.
- `Enter` in Insert mode creates a non-empty todo.
- `Esc` in Insert mode cancels and clears unsaved input.
- `d` deletes only in Normal mode.
- Empty collection actions never panic.

Do not silently add alternate behavior that conflicts with these requirements.

## 10. Dependency discipline

- Use the standard library where it is sufficient.
- Keep dependencies minimal.
- Do not add a package solely for trivial helpers.
- Explain any significant dependency in the implementation notes.
- Run `go mod tidy` only after imports are stable and review resulting changes.

## 11. Makefile requirements

The repository must contain and maintain a practical `Makefile`.

Expected targets:

- `make run`
- `make build`
- `make test`
- `make fmt`
- `make vet`
- `make check`
- `make clean`

Targets must match the actual project structure and must not hide failures.

## 12. Testing requirements

Before committing:

1. Run formatting.
2. Run unit tests.
3. Run `go vet ./...`.
4. Run the complete `make check` target.
5. Build the application.
6. Manually exercise the main mode transitions when terminal execution is available.
7. Resize the terminal or test representative `tea.WindowSizeMsg` values.

Add tests for every bug fixed and for non-trivial state transitions.

## 13. Definition of done

A task is complete only when:

- Required behavior is implemented.
- Existing behavior remains intact.
- Tests and static checks pass.
- The app builds successfully.
- Responsive behavior was validated.
- Documentation is updated if behavior or structure changed.
- `TASKS.md` accurately reflects completion.
- `git diff` contains no unrelated edits.

## 14. Agent communication

- State assumptions explicitly in implementation notes.
- Report failures honestly.
- Do not claim a test passed unless it was actually executed successfully.
- Do not stop after writing code; verify it.
- The user handles pushing the branch to the remote repository.

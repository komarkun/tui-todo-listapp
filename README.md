# ◆ TUI Todo

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A fast, keyboard-first todo manager for the terminal — built with [Go](https://go.dev), [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), and [Lip Gloss](https://github.com/charmbracelet/lipgloss), styled entirely in [Catppuccin Mocha](https://github.com/catppuccin/catppuccin).

No mouse, no accounts, no cloud — just `j`/`k`, `a`, `Enter`, and `d`. Todos persist locally as JSON and reload automatically. The interface reflows live for full-screen terminals and tmux splits (vertical, horizontal, 2×2) instead of assuming a fixed size.

```text
 TASKS  ◆ TUI Todo  1/3 done                                    NORMAL
  List                                                            Done?
────────────────────────────────────────────────────────────────────────
› Update Kubernetes manifests                                         ✓
  Write deployment documentation                                      ○
  Review staging logs                                                 ○

? hide · a add · ↑/k up · ↓/j down · space/enter toggle · d delete · q quit
```

## Features

- **Modal, keyboard-only interaction** — Normal mode to navigate and act, Insert mode to type. No key ever fights you: `q` quits in Normal mode and is just the letter `q` in Insert mode.
- **Live completion tracking** — the header shows a running `done/total` count as you toggle todos.
- **Responsive by construction** — width and height are recalculated on every resize; the table layout collapses to an inline compact layout in narrow panes, and to a safe "terminal too small" message rather than overflowing or panicking.
- **Categorized, self-collapsing help** — press `?` for a full, color-coded key reference; it automatically drops to a shorter form (and finally to a `? help` hint) as the pane narrows.
- **Local, atomic persistence** — todos are saved to a single JSON file after every change, with an atomic write so a failed save can never corrupt existing data.
- **One consistent palette** — every color in the app is a named Catppuccin Mocha token from a single theme file; nothing is hardcoded inline.

## Install & run

Requires Go 1.25+.

```sh
git clone https://github.com/komarkun/tui-todo-listapp.git
cd tui-todo-listapp
make run
```

Or build a standalone binary:

```sh
make build      # writes ./bin/tui-todo
./bin/tui-todo
```

Or install it straight from source:

```sh
go install ./cmd/tui-todo
```

## Usage

The app starts in **Normal mode**.

| Key | Action |
|---|---|
| `j` / `↓` | Select next todo |
| `k` / `↑` | Select previous todo |
| `a` | Enter Insert mode to add a todo |
| `Enter` / `Space` | Toggle completion of the selected todo |
| `d` | Delete the selected todo |
| `?` | Expand/collapse the help footer |
| `q` / `Ctrl+C` | Quit |

In **Insert mode**: type normally, `Enter` saves (empty/whitespace input is ignored), `Esc` cancels and discards, `Ctrl+C` quits.

See [`docs/keybindings.md`](docs/keybindings.md) for the authoritative key map and [`docs/state-machine.md`](docs/state-machine.md) for the full mode-transition diagram.

## Persistence

Todos are saved after every add, toggle, and delete to:

```text
$XDG_CONFIG_HOME/tui-todo-listapp/todos.json
```

typically `~/.config/tui-todo-listapp/todos.json` on Linux. Writes go to a temp file in the same directory and are renamed into place, so an interrupted or failing write never corrupts the existing file. A missing file just starts with an empty list.

## Development

```sh
make         # interactive target picker (needs fzf; falls back to `make help`)
make help    # list all targets
make check   # fmt + test + vet + build, in that order
```

| Target | Does |
|---|---|
| `make run` | Run from source |
| `make build` | Build `./bin/tui-todo` |
| `make test` | Run the test suite |
| `make fmt` | `gofmt -w` the codebase |
| `make vet` | `go vet ./...` |
| `make check` | fmt → test → vet → build |
| `make clean` | Remove `./bin` |

### Project layout

```text
.
├── cmd/tui-todo/     entry point
├── internal/app/     Bubble Tea model, layout engine, rendering
├── internal/todo/    domain model (add/toggle/delete/selection)
├── internal/storage/ JSON persistence
├── internal/theme/   centralized Catppuccin Mocha tokens
└── docs/             keybindings and state-machine reference
```

See [`ARCHITECTURE.md`](ARCHITECTURE.md) for the full design rationale.

## Documentation

| File | Contents |
|---|---|
| [`PRD.md`](PRD.md) | Product requirements and acceptance criteria |
| [`DESIGN.md`](DESIGN.md) | UI, interaction, responsive-layout, and theme specification |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Package structure and state ownership |
| [`docs/keybindings.md`](docs/keybindings.md) | Authoritative key map |
| [`docs/state-machine.md`](docs/state-machine.md) | Mode transitions |
| [`design/tui-todo-listapp.drawio`](design/tui-todo-listapp.drawio) | Original visual design source |
| [`AGENTS.md`](AGENTS.md) | Instructions for AI coding agents working in this repo |

## Contributing

Issues and pull requests are welcome. Before opening a PR:

1. Run `make check` and make sure it's clean.
2. Keep the Catppuccin Mocha palette centralized in `internal/theme` — no raw hex colors in rendering code.
3. If you change behavior, update the relevant doc (`DESIGN.md`, `docs/keybindings.md`, `docs/state-machine.md`) in the same PR.

If you're using an AI coding agent, it should read [`AGENTS.md`](AGENTS.md) first — it's the authoritative process doc for this repo.

## License

[MIT](LICENSE) © 2026 komarkun

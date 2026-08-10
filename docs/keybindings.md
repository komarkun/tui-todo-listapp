# Keybindings

This file is the authoritative keybinding specification.

## Normal mode

| Key | Action |
|---|---|
| `j` | Select next todo |
| `Down` | Select next todo |
| `k` | Select previous todo |
| `Up` | Select previous todo |
| `a` | Enter Insert mode |
| `Enter` | Toggle selected todo completion |
| `Space` | Toggle selected todo completion |
| `d` | Delete selected todo |
| `?` | Toggle help display |
| `q` | Quit application |
| `Ctrl+C` | Quit application |

Rules:

- Navigation, toggle, and delete are safe no-ops when the collection is empty.
- `Space` toggles only in Normal mode; in Insert mode it inserts a space.
- `?` expands/collapses footer help. The collapsed footer displays `? help`.
- Navigation must not move selection outside valid bounds.
- Repeated movement may clamp at the first/last item; wrapping is not required for MVP.

## Insert mode

| Key | Action |
|---|---|
| Printable keys | Edit todo input |
| `Enter` | Save non-empty todo and return to Normal mode |
| `Esc` | Cancel, clear unsaved input, and return to Normal mode |
| `Ctrl+C` | Quit application |

Rules:

- `q` inserts the letter `q`; it does not quit.
- Empty or whitespace-only input is not saved.
- Input is cleared after successful save.
- Input is cleared after cancel.

## Future bindings

Do not implement future bindings during MVP without updating the PRD, DESIGN.md, and this file.

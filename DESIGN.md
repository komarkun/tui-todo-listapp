# TUI Todo Design Specification

## 1. Design source

The original diagram is stored at:

```text
design/tui-todo-listapp.drawio
```

The diagram communicates visual intent. This document is authoritative for behavior, responsive rules, and edge cases when the diagram is ambiguous.

## 2. Design principles

- Keyboard-first
- Modal and predictable
- Minimal visual noise
- Responsive to terminal cells, not monitor pixels
- Clear focus and selection
- Graceful degradation in narrow or short tmux panes
- Catppuccin Mocha throughout

## 3. Application regions

The screen has four logical regions:

```text
┌──────────────────────────────────────────────────────┐
│ Header: app identity and current mode                │
├──────────────────────────────────────────────────────┤
│ Main content: column header, rows, or empty state     │
│ Content expands to consume remaining height           │
├──────────────────────────────────────────────────────┤
│ Insert input, only in Insert mode                     │
├──────────────────────────────────────────────────────┤
│ Footer/help, always pinned to the bottom              │
└──────────────────────────────────────────────────────┘
```

The content region receives all remaining usable height after fixed regions are calculated.

## 4. Modes

### 4.1 Normal mode

- Default mode at startup
- Todo list has focus
- One row may be selected when at least one todo exists
- Header displays `NORMAL`
- Footer displays `? help` by default and toggles expanded Normal-mode shortcuts with `?`
- Input is inactive and should not show an editing cursor

### 4.2 Insert mode

- Activated by `a` from Normal mode
- Text input receives focus
- Header displays `INSERT`
- Footer displays save/cancel shortcuts and remains pinned to the bottom
- Input is pinned directly above the footer
- Existing selected row remains visually secondary
- Unsaved input is temporary until `Enter`

## 5. Wide/medium layout

Use a table-like presentation when sufficient width exists:

```text
┌──────────────────────────────────────────────────────┐
│ TASKS  ◆ TUI Todo  2/3 done               NORMAL   │
├──────────────────────────────────────────────────────┤
│ List                                           Done? │
│ › Update Kubernetes manifests                      ✓ │
│   Write deployment documentation                   ○ │
│   Review staging logs                              ✓ │
│                                                      │
├──────────────────────────────────────────────────────┤
│ ? help                                               │
└──────────────────────────────────────────────────────┘
```

Rules:

- `Done?` uses a compact fixed-width right column so the completion symbol remains visible.
- `List` receives the remaining width and truncates before it can hide `Done?`.
- The selected row uses a distinct background and leading `›` marker.
- Completion status uses symbols rather than words, and the symbol itself is colored (Green for `✓`, Sky for `○`) as an additional, non-exclusive cue.
- A row for a completed todo is rendered in a dimmed/faint style (whole row, not just the text) once it is no longer selected, so finished items visually recede without relying on the checkmark alone.
- The header shows a live `done/total` counter (e.g. `2/3 done`) once at least one todo exists. It is the lowest-priority header element and is the first thing dropped when width is tight — see §11.

## 6. Narrow layout

When the separate completion column would make todo text unusable, move the status inline:

```text
┌──────────────────────────┐
│ ◆ TUI Todo      NORMAL   │
├──────────────────────────┤
│ › ✓ Update manifests     │
│   ○ Write documentation  │
│   ○ Review staging logs  │
├──────────────────────────┤
│ ? help                   │
└──────────────────────────┘
```

Responsive breakpoints must be based on content fit and measured terminal-cell width. Exact constants may be adjusted during implementation and testing; they must be centralized and explained.

## 7. Short-height layout

When height is constrained:

1. Preserve at least one visible content row when possible.
2. Collapse verbose footer hints.
3. Remove decorative separators before removing essential state.
4. Keep the current mode visible.
5. Keep the input visible in Insert mode and pinned directly above the footer.
6. Keep the footer/help line pinned to the bottom when the pane is large enough to operate.
7. If the pane is too small to operate safely, render a compact message such as:

```text
Terminal too small
Resize pane to continue
```

The application must not panic or compute negative component sizes.

## 8. Empty state

Preferred wide rendering:

```text
                    ◇
                 Empty list
              Press a to add
```

The `◇` accent is muted (Subtext0) and purely decorative; it is centered above the title and only appears when there is enough height for the 3-line block.

Compact rendering:

```text
Empty list — press a to add
```

The first line and action hint must remain visible wherever practical. Every line in the empty state — including blank filler lines used to vertically center it — must carry the app's base background explicitly rather than relying on an outer wrapper, so no line falls back to the terminal's default background color.

## 9. Todo rows

Each row includes:

- Selection state
- Completion indicator
- Todo text

Recommended indicators:

- Completed: `✓`
- Incomplete: `○`

Selection should not depend only on color. Include one or more of:

- A leading marker such as `›`
- Bold text
- Contrasting background
- Accent border/edge

Long todo text must be truncated by visible display width, accounting for Unicode width. Never slice arbitrary bytes.

## 10. Input area

Insert mode example:

```text
Add todo: write deployment runbook█
```

Requirements:

- Use the Bubbles `textinput` component unless a documented reason justifies otherwise.
- Focus it only in Insert mode.
- Clear it after save or cancel.
- Trim leading/trailing whitespace when validating.
- Empty input must not create a todo.
- The input width follows the available content width.

## 11. Header

Header content priorities, highest first:

1. Application name: `◆ TUI Todo`
2. Active mode badge: `NORMAL` or `INSERT`
3. Optional left label `TASKS`
4. Completion counter badge: `n/total done` (only shown once at least one todo exists)

In narrow layouts, remove the completion counter first, then the optional `TASKS` label. Keep application name and mode when possible. If the terminal is so narrow that name and badge cannot both fit, the mode badge is dropped rather than truncating the app name mid-word.

## 12. Footer/help

Normal collapsed hint (default, `?` not yet pressed):

```text
? help
```

Normal expanded hint after pressing `?`, widest tier:

```text
? hide · a add · ↑/k up · ↓/j down · space/enter toggle · d delete · q quit
```

Normal expanded hint, compact tier (used when the widest tier does not fit):

```text
? hide · a add · space toggle · d del · q quit
```

Insert hint, widest to narrowest tier:

```text
enter save · esc cancel · ctrl+c quit
enter save · esc cancel
enter save
```

Each `key description` pair is one semantic unit and is never split across a line-width boundary — when a tier does not fit the available width, the whole tier is dropped in favor of the next, shorter tier, down to the bare `? help` chip as the final fallback. This guarantees the footer never wraps to a second line and never truncates mid-phrase.

Each pair is also color-coded by what kind of action it represents, so the expanded help reads as categorized at a glance rather than a flat wall of text:

| Category | Tokens |
|---|---|
| Meta (`? hide`, `q quit`, `esc cancel`) | Overlay1 — neutral |
| Create (`a add`) | Green — positive |
| Navigate (`↑/k up`, `↓/j down`) | Sapphire — matches the Normal mode badge |
| Focus/act (`space/enter toggle`, `enter save`) | Mauve — matches selection/focus accents elsewhere |
| Destructive (`d delete`, `ctrl+c quit`) | Red |

The footer is always the bottom line in usable terminal sizes. Use custom rendering rather than Bubbles `help` when it keeps the footer positioning more reliable.

## 13. Catppuccin Mocha tokens

Centralize these tokens in one theme package or file:

| Token | Hex | Suggested use |
|---|---:|---|
| Rosewater | `#F5E0DC` | subtle emphasis |
| Flamingo | `#F2CDCD` | secondary accent |
| Pink | `#F5C2E7` | optional accent |
| Mauve | `#CBA6F7` | selected/focus accent |
| Red | `#F38BA8` | destructive/error |
| Peach | `#FAB387` | warning |
| Yellow | `#F9E2AF` | Insert mode |
| Green | `#A6E3A1` | completed state |
| Teal | `#94E2D5` | optional informational state |
| Sky | `#89DCEB` | optional informational state |
| Sapphire | `#74C7EC` | optional accent |
| Blue | `#89B4FA` | Normal mode |
| Lavender | `#B4BEFE` | secondary focus |
| Text | `#CDD6F4` | primary text |
| Subtext 1 | `#BAC2DE` | secondary text |
| Subtext 0 | `#A6ADC8` | muted text |
| Overlay 2 | `#9399B2` | disabled text |
| Overlay 1 | `#7F849C` | subtle borders |
| Overlay 0 | `#6C7086` | subtle separators |
| Surface 2 | `#585B70` | active border |
| Surface 1 | `#45475A` | selected background |
| Surface 0 | `#313244` | panel/background surface |
| Base | `#1E1E2E` | main background |
| Mantle | `#181825` | alternate background |
| Crust | `#11111B` | deepest background |

Suggested semantic mapping:

- Main background: Crust
- Header/footer background: Mantle
- Input background: Surface 0 with Peach foreground
- Primary text: Text
- Muted hints: Subtext 0
- Selected row: Surface 1 with Rosewater text and `›` marker
- Completed indicator: `✓`
- Incomplete indicator: `○`
- Normal badge: Sapphire
- Insert badge: Peach
- Delete/error: Red

## 14. Accessibility and terminal compatibility

- Do not communicate state by color alone.
- Test with Unicode width-aware helpers.
- Avoid decorative glyphs that commonly render as double-width unexpectedly.
- Provide a safe fallback if strikethrough is unsupported.
- Ensure operation remains understandable on terminals with reduced color capability.

## 15. Animation

No animation is required for MVP. Do not add spinners, transitions, or timers unless they serve a concrete operation.

# State Machine

## Initial state

```text
Application start
      │
      ▼
 NORMAL mode
```

## Normal to Insert

```text
 NORMAL
   │
   │ a
   ▼
 INSERT

Side effects:
- Focus text input
- Clear stale input
- Update mode badge and help
```

## Insert save

```text
 INSERT
   │
   │ Enter with valid trimmed text
   ▼
 Add todo
   │
   ▼
 NORMAL

Side effects:
- Append todo
- Select new todo
- Clear input
- Persist state to `$XDG_CONFIG_HOME/tui-todo-listapp/todos.json` when save succeeds
```

## Insert invalid save

```text
 INSERT
   │
   │ Enter with empty/whitespace text
   ▼
 INSERT

Side effects:
- Do not add todo
- Keep input focused
- Optional non-destructive validation status
```

## Insert cancel

```text
 INSERT
   │
   │ Esc
   ▼
 NORMAL

Side effects:
- Discard unsaved text
- Clear input
- Remove input focus
```

## Normal toggle

```text
 NORMAL + selected todo
   │
   │ Enter or Space
   ▼
 Toggle completion
   │
   ▼
 NORMAL
```

If no todo exists, remain in Normal mode with no state change.

`Space` is only a toggle key in Normal mode. In Insert mode it remains normal text input.

## Normal help toggle

```text
 NORMAL
   │
   │ ?
   ▼
 Toggle expanded footer help
   │
   ▼
 NORMAL
```

The footer remains pinned to the bottom. Insert input remains directly above the footer.

## Normal delete

```text
 NORMAL + selected todo
   │
   │ d
   ▼
 Delete todo
   │
   ▼
 Normalize selection
   │
   ▼
 NORMAL
```

If the deleted todo was the final item, transition to the empty collection state with no selection.

## Quit

```text
 NORMAL -- q ------> Quit
 NORMAL -- Ctrl+C -> Quit
 INSERT -- Ctrl+C -> Quit
```

`q` does not quit from Insert mode.

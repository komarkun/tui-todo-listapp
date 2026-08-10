# Suggested Project Structure

```text
.
├── cmd/
│   └── tui-todo/
│       └── main.go
├── internal/
│   ├── app/
│   ├── todo/
│   ├── storage/
│   └── theme/
├── design/
│   └── tui-todo-listapp.drawio
├── docs/
│   ├── keybindings.md
│   └── state-machine.md
├── AGENTS.md
├── ARCHITECTURE.md
├── DESIGN.md
├── IMPLEMENTATION_PLAN.md
├── OPENCODE_PROMPT.md
├── PRD.md
├── PROJECT_STRUCTURE.md
├── README.md
├── TASKS.md
├── Makefile
└── go.mod
```

This is a starting architecture, not a requirement to create empty packages. The implementation agent should create only structures justified by current code.

`Makefile.example` and `.gitignore.example` are templates. Rename and adapt them when implementation begins, especially if the repository already contains authoritative versions.

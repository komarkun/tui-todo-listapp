APP := tui-todo
BIN := bin/$(APP)

# Catppuccin Mocha accents for terminal output. Always emitted — this is a
# small local dev tool, not a CI log consumer that needs NO_COLOR handling.
BLUE   := \033[38;2;137;180;250m
MAUVE  := \033[38;2;203;166;247m
GREEN  := \033[38;2;166;227;161m
RED    := \033[38;2;243;139;168m
YELLOW := \033[38;2;249;226;175m
TEAL   := \033[38;2;148;226;213m
SUB    := \033[38;2;166;173;200m
BOLD   := \033[1m
RESET  := \033[0m

.PHONY: run build test fmt vet check clean help
.DEFAULT_GOAL := run

help:
	@printf "$(BOLD)$(MAUVE)◆ TUI Todo$(RESET) $(SUB)— make targets$(RESET)\n\n"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "run"   "Run the app from source"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "build" "Build the binary into ./bin"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "test"  "Run the test suite"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "fmt"   "Format all Go source"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "vet"   "Run go vet"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "check" "fmt + test + vet + build, in order"
	@printf "  $(BLUE)%-8s$(RESET) %s\n" "clean" "Remove build output"
	@printf "\n  $(SUB)Default: 'make' with no target runs the app.$(RESET)\n"

run:
	@printf "$(TEAL)▸ launching $(BOLD)$(APP)$(RESET)$(TEAL)...$(RESET)\n"
	go run ./cmd/tui-todo

build:
	@printf "$(BLUE)▸ building $(BOLD)$(BIN)$(RESET)$(BLUE)...$(RESET)\n"
	mkdir -p bin
	go build -o $(BIN) ./cmd/tui-todo
	@printf "$(GREEN)✓ built $(BOLD)$(BIN)$(RESET)\n"

test:
	@printf "$(YELLOW)▸ running tests...$(RESET)\n"
	go test ./...
	@printf "$(GREEN)✓ tests passed$(RESET)\n"

fmt:
	@printf "$(MAUVE)▸ formatting...$(RESET)\n"
	gofmt -w cmd internal

vet:
	@printf "$(MAUVE)▸ vetting...$(RESET)\n"
	go vet ./...
	@printf "$(GREEN)✓ vet clean$(RESET)\n"

check: fmt test vet build
	@printf "$(GREEN)$(BOLD)✓ all checks passed$(RESET)\n"

clean:
	@printf "$(RED)▸ removing bin/$(RESET)\n"
	rm -rf bin

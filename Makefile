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
ROSE   := \033[38;2;245;224;220m
SUB    := \033[38;2;166;173;200m
OVER   := \033[38;2;88;91;112m
BOLD   := \033[1m
RESET  := \033[0m

BAR  := ────────────────────────────────────────────────────────
TAIL := ──────────────────────────────────────────────

.PHONY: run build test fmt vet check clean help
.DEFAULT_GOAL := run

# $(call divider,LABEL,COLORVAR) prints a left-anchored section header:
#   ─╸ LABEL ─────────────────────────────────────
define divider
	@printf "$(OVER)─╸$(RESET) $($(2))$(BOLD)%s$(RESET) $(OVER)$(TAIL)$(RESET)\n" "$(1)"
endef

# $(call banner,RIGHT-LABEL) prints the boxed app banner.
define banner
	@printf "$(MAUVE)╭$(BAR)╮$(RESET)\n"
	@printf "$(MAUVE)│$(RESET)  $(BOLD)$(ROSE)◆ TUI Todo$(RESET)%*s$(SUB)%s$(RESET)  $(MAUVE)│$(RESET)\n" 34 "" "$(1)"
	@printf "$(MAUVE)╰$(BAR)╯$(RESET)\n"
endef

help:
	$(call banner,Makefile)
	@printf "\n"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "run"   "Run the app from source"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "build" "Build the binary into ./bin"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "test"  "Run the test suite"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "fmt"   "Format all Go source"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "vet"   "Run go vet"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "check" "fmt → test → vet → build, in order"
	@printf "  $(MAUVE)┃$(RESET) $(BLUE)%-8s$(RESET) %s\n" "clean" "Remove build output"
	@printf "\n  $(OVER)%s$(RESET)\n" "$(BAR)"
	@printf "  $(SUB)Default: 'make' with no target runs the app.$(RESET)\n"

run:
	$(call divider,launching $(APP),TEAL)
	go run ./cmd/tui-todo

build:
	$(call divider,building $(BIN),BLUE)
	@mkdir -p bin
	@go build -o $(BIN) ./cmd/tui-todo
	@printf "  $(GREEN)✓ built$(RESET) $(BOLD)%s$(RESET)\n" "$(BIN)"

test:
	$(call divider,running tests,YELLOW)
	@go test ./...
	@printf "  $(GREEN)✓ tests passed$(RESET)\n"

fmt:
	$(call divider,formatting,MAUVE)
	@gofmt -w cmd internal

vet:
	$(call divider,vetting,MAUVE)
	@go vet ./...
	@printf "  $(GREEN)✓ vet clean$(RESET)\n"

check: fmt test vet build
	@printf "\n"
	@printf "$(GREEN)╭$(BAR)╮$(RESET)\n"
	@printf "$(GREEN)│$(RESET)  $(BOLD)✓ all checks passed$(RESET)%*s$(GREEN)│$(RESET)\n" 35 ""
	@printf "$(GREEN)╰$(BAR)╯$(RESET)\n"

clean:
	$(call divider,removing bin/,RED)
	@rm -rf bin

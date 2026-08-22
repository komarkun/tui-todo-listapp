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

# Terminal width, read once per `make` invocation (so it reflects the actual
# tmux pane it's running in — vertical split, horizontal split, 4-pane grid,
# whatever), capped so a huge monitor doesn't get a comically wide box.
COLS  := $(shell tput cols 2>/dev/null || echo 80)
WIDTH := $(shell c=$(COLS); [ "$$c" -gt 78 ] && c=78; echo $$c)
BAR   := $(shell printf "%*s" $$(( $(WIDTH) - 2 )) "" | sed 's/ /─/g')

# Below this width a bordered box would itself overflow the pane and wrap,
# which looks worse than no box — so boxed elements fall back to a plain
# line instead of a broken one. See ARCHITECTURE.md §9 for why content is
# never truncated to force it into a border: same rule applies here as in
# the TUI's own footer — drop decoration whole, never slice it.
BOXMIN := 44

.PHONY: run build test fmt vet check clean help menu
.DEFAULT_GOAL := menu

# $(call divider,LABEL,COLORVAR) prints a left-anchored section header whose
# trailing rule is sized to the current pane width:
#   ─╸ LABEL ─────────────────────────────────────
# Below BOXMIN it drops the rule entirely rather than wrapping.
define divider
	@label="$(1)"; \
	if [ $(WIDTH) -lt $(BOXMIN) ]; then \
		printf "$($(2))$(BOLD)%s$(RESET)\n" "$$label"; \
	else \
		lw=$$(printf '%s' "$$label" | wc -m); \
		tw=$$(( $(WIDTH) - 4 - lw )); [ $$tw -lt 2 ] && tw=2; \
		tail=$$(printf "%*s" $$tw "" | sed 's/ /─/g'); \
		printf "$(OVER)─╸$(RESET) $($(2))$(BOLD)%s$(RESET) $(OVER)%s$(RESET)\n" "$$label" "$$tail"; \
	fi
endef

# $(call banner,RIGHT-LABEL) prints the boxed app banner, padded to fit
# RIGHT-LABEL of any length, or a plain line below BOXMIN.
define banner
	@if [ $(WIDTH) -lt $(BOXMIN) ]; then \
		printf "$(BOLD)$(ROSE)◆ TUI Todo$(RESET) $(SUB)%s$(RESET)\n" "$(1)"; \
	else \
		left="  ◆ TUI Todo"; right="$(1)"; \
		lw=$$(printf '%s' "$$left" | wc -m); rw=$$(printf '%s' "$$right" | wc -m); \
		gap=$$(( $(WIDTH) - 4 - lw - rw )); [ $$gap -lt 1 ] && gap=1; \
		printf "$(MAUVE)╭$(BAR)╮$(RESET)\n"; \
		printf "$(MAUVE)│$(RESET)$(BOLD)$(ROSE)%s$(RESET)%*s$(SUB)%s$(RESET)  $(MAUVE)│$(RESET)\n" "$$left" $$gap "" "$$right"; \
		printf "$(MAUVE)╰$(BAR)╯$(RESET)\n"; \
	fi
endef

# $(call successbox,MESSAGE) prints a boxed, celebratory result line, padded
# to fit MESSAGE of any length, or a plain line below BOXMIN.
define successbox
	@if [ $(WIDTH) -lt $(BOXMIN) ]; then \
		printf "$(GREEN)$(BOLD)✓ %s$(RESET)\n" "$(1)"; \
	else \
		msg="  ✓ $(1)"; mw=$$(printf '%s' "$$msg" | wc -m); \
		gap=$$(( $(WIDTH) - 2 - mw )); [ $$gap -lt 0 ] && gap=0; \
		printf "$(GREEN)╭$(BAR)╮$(RESET)\n"; \
		printf "$(GREEN)│$(RESET)$(BOLD)%s$(RESET)%*s$(GREEN)│$(RESET)\n" "$$msg" $$gap ""; \
		printf "$(GREEN)╰$(BAR)╯$(RESET)\n"; \
	fi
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
	@printf "  $(SUB)Default: 'make' with no target opens the interactive menu (needs fzf).$(RESET)\n"

# `make` with no target: an arrow-key, Catppuccin-styled fzf picker over the
# targets below. Falls back to the plain `help` listing if fzf isn't
# installed — never a hard failure just because an optional tool is missing.
menu:
	@if command -v fzf >/dev/null 2>&1; then \
		choice=$$(printf '%-8s %s\n' \
			"run"   "Run the app from source" \
			"build" "Build the binary into ./bin" \
			"test"  "Run the test suite" \
			"fmt"   "Format all Go source" \
			"vet"   "Run go vet" \
			"check" "fmt → test → vet → build, in order" \
			"clean" "Remove build output" \
			| fzf --height=~50% --layout=reverse --border=rounded \
				--prompt='◆ make ❯ ' --pointer='›' \
				--color='bg+:#313244,bg:#1e1e2e,spinner:#f5e0dc,hl:#f38ba8' \
				--color='fg:#cdd6f4,header:#f38ba8,info:#cba6f7,pointer:#cba6f7' \
				--color='marker:#a6e3a1,fg+:#cdd6f4,prompt:#f9e2af,hl+:#f38ba8' \
				--color='border:#585b70'); \
		[ -z "$$choice" ] && exit 0; \
		target=$$(printf '%s\n' "$$choice" | awk '{print $$1}'); \
		$(MAKE) --no-print-directory $$target; \
	else \
		printf "$(SUB)fzf not found — install it for an interactive menu: https://github.com/junegunn/fzf$(RESET)\n\n"; \
		$(MAKE) --no-print-directory help; \
	fi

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
	$(call successbox,all checks passed)

clean:
	$(call divider,removing bin/,RED)
	@rm -rf bin

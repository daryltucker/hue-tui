.PHONY: build run test clean install lint vhs demo ui-shots check fmt-check test-race vet hooks

# Binary name
BINARY=hue

# Build directory
BUILD_DIR=build

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOVET=$(GOCMD) vet

# Build flags
LDFLAGS=-ldflags "-s -w"

# Default target
all: build

# Build the binary
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY) ./cmd/hue

# Build for multiple platforms
build-all: build-linux build-darwin build-windows

build-linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 ./cmd/hue
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-arm64 ./cmd/hue

build-darwin:
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 ./cmd/hue
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 ./cmd/hue

build-windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe ./cmd/hue

# Run the application
run: build
	./$(BINARY)

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# ---------------------------------------------------------------------------
# Quality gate -- the local pre-commit primitive (ROADMAP Phase T)
# ---------------------------------------------------------------------------

# Non-destructive format check: fails if any MODULE package needs gofmt.
# Scoped via `go list` (skips dot/underscore dirs) so tooling like .ivaldi/
# backups never enters the check. Complements `fmt`, which rewrites in place.
fmt-check:
	@un=$$(gofmt -l $$(go list -f '{{.Dir}}' ./...)); if [ -n "$$un" ]; then echo "gofmt needed (run 'make fmt'):"; echo "$$un"; exit 1; fi

# Tests under the race detector -- matches the CI `-race` gate.
test-race:
	$(GOTEST) -race ./...

# check: format + vet + race tests + build. Lint is intentionally EXCLUDED:
# local golangci-lint is broken against go1.27 (decisions.md 2026-09-12); CI
# is the source of truth for lint. Devs and the pre-commit hook both call this.
check: fmt-check vet test-race build
	@echo "check: all local quality gates green"

# ---------------------------------------------------------------------------
# Hook wiring verification -- dispatcher pattern (see README "Git Hooks")
# ---------------------------------------------------------------------------

# The host sets core.hooksPath GLOBALLY at a dispatcher that runs host-wide
# checks (privacy, divergence) and then execs this repo's .githooks/<name>.
# This target VERIFIES that wiring on this clone. It deliberately does NOT
# set a local core.hooksPath: a local override replaces the global hooks and
# breaks the dispatcher pattern.
# Documented exception (README "Git Hooks"): on a host WITHOUT the user-wide
# system, `git config core.hooksPath .githooks` is the manual opt-in. That
# state verifies OK here - repo gates active, host-wide checks reported
# absent. (Cold audit 2026-12-08, should-fix 2: the verifier used to FAIL
# the exact setup the README documents.)
hooks:
	@gp="$$(git config --global --get core.hooksPath)"; \
	lp="$$(git config --local --get core.hooksPath)"; \
	if [ -n "$$lp" ]; then lp_dir="$$(cd "$$lp" 2>/dev/null && pwd)"; else lp_dir=""; fi; \
	repo_dir="$$(pwd)/.githooks"; \
	if [ -z "$$gp" ] || [ ! -x "$$gp/dispatcher" ]; then \
		if [ -n "$$lp" ] && [ "$$lp_dir" != "$$repo_dir" ]; then \
			echo "hooks: FAIL - local core.hooksPath is set ('$$lp') but does not resolve to .githooks; the repo gates will not run. Fix: git config core.hooksPath .githooks"; exit 1; \
		fi; \
		if [ -z "$$gp" ] && [ "$$lp_dir" = "$$repo_dir" ]; then \
			if [ -x .githooks/pre-commit ] && [ -x .githooks/pre-push ]; then \
				echo "hooks: OK - manual opt-in verified (local core.hooksPath=.githooks; no host dispatcher on this machine, so host-wide checks do not run)"; exit 0; \
			fi; \
			echo "hooks: FAIL - manual opt-in is set (core.hooksPath=.githooks) but .githooks/ hooks are missing or not executable"; exit 1; \
		fi; \
		if [ -z "$$gp" ]; then \
			echo "hooks: FAIL - no hook wiring detected. Install the host hook system (global core.hooksPath -> dispatcher), or enable the documented manual opt-in: git config core.hooksPath .githooks"; exit 1; \
		fi; \
		echo "hooks: FAIL - core.hooksPath is set ('$$gp') but there is no executable dispatcher there; host hook system broken. Fix: reinstall it, or unset it and use the manual opt-in"; exit 1; \
	fi; \
	if [ -n "$$lp" ]; then \
		echo "hooks: FAIL - local core.hooksPath is set ('$$lp'); it replaces the global hooks. Fix: git config --unset core.hooksPath"; exit 1; \
	fi; \
	if [ ! -x .githooks/pre-commit ] || [ ! -x .githooks/pre-push ]; then \
		echo "hooks: FAIL - .githooks/ hooks missing or not executable"; exit 1; \
	fi; \
	echo "hooks: OK - dispatcher pattern verified (host checks + repo gates, no local override)"

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Install the binary to GOPATH/bin
install:
	$(GOCMD) install ./cmd/hue

# Run go vet
vet:
	$(GOVET) ./...

# Format code
fmt:
	$(GOCMD) fmt ./...

# Lint (requires golangci-lint)
lint:
	golangci-lint run

# Development build with race detector
dev:
	$(GOBUILD) -race -o $(BINARY) ./cmd/hue

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  build-all    - Build for all platforms"
	@echo "  run          - Build and run"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  check        - Local quality gate: fmt-check + vet + test -race + build"
	@echo "  fmt-check    - Fail if any file needs gofmt (non-destructive)"
	@echo "  test-race    - Run tests with the race detector"
	@echo "  hooks        - Verify hook wiring (host dispatcher + repo .githooks, no local override)"
	@echo "  ui-shots     - Render key-screen PNGs to build/screens/ (requires vhs)"
	@echo "  clean        - Clean build artifacts"
	@echo "  deps         - Download and tidy dependencies"
	@echo "  install      - Install to GOPATH/bin"
	@echo "  vet          - Run go vet"
	@echo "  fmt          - Format code"
	@echo "  lint         - Run linter (requires golangci-lint)"
	@echo "  dev          - Build with race detector"
	@echo "  vhs          - Generate demo GIF with VHS"
	@echo "  demo         - Run in demo mode"

# Generate demo GIF (requires vhs: https://github.com/charmbracelet/vhs)
vhs: build
	vhs demo/demo.tape

# Run in demo mode
demo: build
	./$(BINARY) --demo

# ---------------------------------------------------------------------------
# UI screenshots -- render the key screens to PNGs for visual review
# ---------------------------------------------------------------------------

# Drive the TUI through its key screens with VHS and write one PNG per screen
# to build/screens/ (git-ignored), for judging layout, colors, truncation and
# alignment visually. The GIF in the same dir is a byproduct. Requires vhs:
# https://github.com/charmbracelet/vhs
ui-shots: build
	vhs demo/ui-screens.tape

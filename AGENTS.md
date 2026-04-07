# Repository Guidelines

## Project Overview

Bubble Writer is a terminal-based typing practice game built in Go. It uses the Charm stack (Bubbletea for TUI, Lipgloss for styling), SQLite for persistence (text cache + analytics), and OpenRouter as an optional LLM backend for generating practice texts. The entire program is a single `tea.Program` — no HTTP server.

## Architecture & Data Flow

```
CLI (cmd/bubble-writer/main.go)
  → config.LoadConfig + Validate
  → app.NewApp (constructs all subsystems)
  → tea.NewProgram(app)

app.App implements tea.Model (Init/Update/View)
  ├── game.Model        — typing state machine (Ready → Typing → Finished)
  ├── ui.Renderer       — Lipgloss-based view rendering
  ├── game.TextProvider  — hardcoded + cached text rotation
  ├── llm.TextGenerator  — cache-aside LLM text generation
  │     └── llm.OpenRouterClient (fasthttp, SSE streaming)
  │     └── llm.TextCache (SQLite, WAL mode, TTL cleanup)
  └── analytics.Store    — SQLite session/keystroke analytics
```

**Message flow**: Bubbletea messages (`TickMsg`, `TextGeneratedMsg`, `TextStreamChunkMsg`, etc.) drive all state transitions. Key input dispatches per `game.State`. Analytics saved via goroutine on game completion.

**Key interfaces**:
- `llm.Client` — HTTP-level LLM operations (generate, stream, models, health)
- `llm.Generator` — domain-level text generation with cache + validation

## Key Directories

| Path | Purpose |
|---|---|
| `cmd/bubble-writer/` | Binary entry point, CLI flag parsing |
| `internal/app/` | Bubbletea model, message types, update/view logic |
| `internal/game/` | Game state machine, stats (WPM/accuracy), timer, text provider |
| `internal/llm/` | OpenRouter client, text generator, SQLite text cache, types |
| `internal/analytics/` | Session logging, keystroke tracking, SQLite analytics store |
| `internal/config/` | YAML config loading, validation, env overrides |
| `internal/ui/` | Lipgloss renderer, themes (dracula/light/cyberpunk/monochrome) |
| `configs/` | `default.yaml` — default configuration |

## Development Commands

```bash
make dev            # go run ./cmd/bubble-writer
make build          # go build -o ./bubble-writer ./cmd/bubble-writer (dev)
make build-prod     # CGO_ENABLED=1, stripped binary
make test           # go test -v ./...
make test-coverage  # generates coverage.out
make fmt            # gofmt -s -w
make lint           # golangci-lint run
make vet            # go vet ./...
make check          # fmt + vet + lint + test
make clean          # remove binary, coverage, logs, db files
make deps           # go mod download + tidy + verify
make tools-install  # install golangci-lint
```

Shortcuts: `make b` (build), `make r` (run), `make t` (test), `make c` (check).

## Code Conventions & Patterns

**Naming**: Standard Go — exported PascalCase, unexported camelCase. Packages are single lowercase words (`game`, `llm`, `analytics`).

**Error handling**: Return `error` from functions; wrap with context. In Bubbletea `Update`, errors become `ErrorMsg` messages displayed in the UI. No panics for recoverable errors.

**State machine**: `game.State` is an iota enum (`ReadyState`, `TypingState`, `FinishedState`) with predicate methods (`IsActive`, `IsFinished`, `CanStart`). The `app.Update` method dispatches key handling per state.

**Value types vs pointers**: `game.Model` and `game.Stats` are value types (copied into `app.App`). Stores and clients are pointer types.

**Concurrency**: Analytics saves and cache access updates run in goroutines. Text cache has a background hourly cleanup goroutine. LLM generation returns `tea.Cmd` for async Bubbletea integration.

**Cache-aside pattern**: `TextGenerator.GeneratePracticeText` checks `TextCache` → generates via `Client` on miss → validates/cleans → stores. Validation enforces min 50 chars, min 10 words, avg word length 2–15, <20% punctuation.

**Config loading order**: `configs/default.yaml` → env var overrides (`BUBBLE_WRITER_THEME`, `BUBBLE_WRITER_DIFFICULTY`) → CLI flags (`-config`, `-theme`).

## Important Files

| File | Role |
|---|---|
| `cmd/bubble-writer/main.go` | Entry point, CLI flags, program bootstrap |
| `internal/app/app.go` | Core `tea.Model` — owns all subsystems |
| `internal/app/messages.go` | All Bubbletea message type definitions |
| `internal/game/model.go` | Typing game model, state transitions |
| `internal/game/stats.go` | WPM/accuracy calculation |
| `internal/llm/client.go` | OpenRouter HTTP client (fasthttp, SSE) |
| `internal/llm/generator.go` | Text generation with cache + validation |
| `internal/llm/cache.go` | SQLite text cache (WAL, TTL cleanup) |
| `internal/analytics/store.go` | SQLite analytics persistence |
| `internal/config/config.go` | Config struct, YAML loading, validation |
| `configs/default.yaml` | Default configuration |
| `.env.example` | `OPENROUTER_API_KEY` — optional LLM key |

## Runtime & Tooling

- **Go 1.24.0** required
- **CGO_ENABLED=1** required (go-sqlite3 dependency)
- **No container infrastructure** — runs as a native binary
- **golangci-lint** for linting (install via `make tools-install`)
- **godotenv** loads `.env` at startup
- XDG-style paths: `~/.config/bubble-writer`, `~/.cache/bubble-writer`, `~/.local/share/bubble-writer`

Key dependencies: `bubbletea`, `lipgloss`, `go-sqlite3`, `fasthttp`, `yaml.v3`, `godotenv`.

## Testing & QA

- **Framework**: stdlib `testing` only — no third-party test libraries
- **No mocks**: all tests use real types and real SQLite (via `t.TempDir()`)
- **Patterns**:
  - Table-driven tests with anonymous structs for enum/threshold assertions
  - Direct state-manipulation tests for model and state machine logic
  - `newTestStore(t)` helper returns `(*Store, func())` for DB test isolation
  - Env var tests use `os.Setenv` + `defer os.Unsetenv`
- **Test locations**: `*_test.go` files colocated with source in `internal/game/`, `internal/analytics/`, `internal/config/`
- **No CI/CD** configuration present
- **Run**: `make test` or `go test -v ./...`
- **Coverage**: `make test-coverage` → `coverage.out`; `make test-coverage-html` for browser view

# Code Style and Conventions

## Go Standards
- Standard `gofmt` formatting
- Single `package main` — flat structure, no sub-packages
- Exported functions use PascalCase, unexported use camelCase

## Error Handling
- Error wrapping: `fmt.Errorf("context: %w", err)`
- Failed operations logged, pipeline continues, summary printed at end
- Atomic writes: write to `.tmp` then `os.Rename` to prevent partial state

## Concurrency
- Goroutines with `sync.WaitGroup`
- Semaphore pattern via buffered channel for concurrency limiting
- Results collected in pre-allocated slice indexed by goroutine

## Testing
- Stdlib `testing` only — no external test frameworks
- Table-driven tests with `t.Run` subtests
- `t.TempDir()` for filesystem tests
- `t.Setenv()` for environment variable tests
- `httptest.NewServer` for HTTP API mocking
- Test files colocated: `foo.go` / `foo_test.go`
- No mocking frameworks — manual test doubles

## CLI
- `flag.FlagSet` for argument parsing (not cobra or similar)
- Environment variables for secrets (`GITHUB_TOKEN`)
- Flags for configuration (`--backup-dir`, `--concurrency`, `--dry-run`)

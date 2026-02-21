# git-backup

CLI tool to back up all GitHub repositories as zipped mirror clones.

## Tech Stack

<tech_stack>
- **Language:** Go (1.25.6)
- **Dependencies:** `google/go-github/v69`, `golang.org/x/oauth2`, Go standard library
- **Auth:** `GITHUB_TOKEN` environment variable
- **Build:** `go build -o git-backup .`
- **Binary name:** `git-backup`
</tech_stack>

## Project Structure

<structure>
Flat single-package (`package main`), no nested packages.

- `main.go` - Entry point, pipeline orchestration
- `config.go` - CLI flag parsing, Config struct
- `github.go` - GitHub API: list repos (Repo struct)
- `clone.go` - `git clone --mirror`, HEAD SHA extraction
- `zipper.go` - zip/unzip operations
- `sync.go` - Sync logic (compare + update backup dir), SyncAction struct
- `naming.go` - Repo naming conventions (owner--repo format)
- `docs/plans/` - Design and implementation docs
</structure>

## Commands

<commands>
```bash
# Build
go build -o git-backup .

# Run tests
go test ./...

# Run with verbose tests
go test -v ./...

# Run specific test
go test -run TestName ./...

# Run the tool
GITHUB_TOKEN=ghp_xxx ./git-backup --backup-dir /path/to/backups
```
</commands>

## Code Conventions

<conventions>
- Standard Go conventions (gofmt)
- Table-driven tests with `t.Run` subtests
- `t.Setenv` for environment variables in tests
- Error wrapping with `fmt.Errorf("context: %w", err)`
- No external test frameworks - stdlib `testing` only
- Atomic file writes (write to `.tmp` then rename)
- Parallel operations with goroutines + semaphore pattern
</conventions>

## Testing Patterns

<testing>
- Test files are colocated: `foo.go` / `foo_test.go`
- Tests use `t.TempDir()` for filesystem tests
- HTTP tests use `httptest.NewServer` for API mocking
- Tests use `t.Setenv` for environment variables
- No mocking frameworks - manual test doubles
</testing>

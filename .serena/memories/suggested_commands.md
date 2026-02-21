# Suggested Commands

## Build
```bash
go build -o git-backup .
```

## Test
```bash
# Run all tests
go test ./...

# Verbose output
go test -v ./...

# Run specific test
go test -run TestName ./...

# Run tests with race detector
go test -race ./...
```

## Format & Lint
```bash
# Format code
gofmt -w .

# Vet (static analysis)
go vet ./...
```

## Run
```bash
GITHUB_TOKEN=ghp_xxx ./git-backup --backup-dir /path/to/backups
GITHUB_TOKEN=ghp_xxx ./git-backup --backup-dir /path/to/backups --concurrency 8
GITHUB_TOKEN=ghp_xxx ./git-backup --backup-dir /path/to/backups --dry-run
```

## Dependencies
```bash
go mod tidy
```

## System (macOS/Darwin)
- `git` - version control
- Standard unix tools: `ls`, `cd`, `grep`, `find`, `rm`, `mv`, `cp`
- `zip`/`unzip` - archive operations (though handled in Go code)

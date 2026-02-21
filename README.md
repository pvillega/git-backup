# git-backup

CLI tool to back up all your GitHub repositories as zipped mirror clones.

## Features

- Backs up all repos you have access to (personal, org, forks)
- Full mirror clones (preserves all branches, tags, history)
- Smart sync: only updates changed repos (compares HEAD SHA)
- Zips remaining unzipped folders in backup dir
- Parallel cloning with configurable concurrency
- Dry-run mode
- Atomic writes (no partial backups)

## Prerequisites

- Go 1.21+
- `git` CLI installed
- GitHub personal access token with `repo` scope

## Installation

```bash
go install github.com/pvillega/git-backup@latest
```

Or build from source:

```bash
git clone https://github.com/pvillega/git-backup.git
cd git-backup
go build -o git-backup .
```

## Usage

```bash
export GITHUB_TOKEN=ghp_your_token_here
./git-backup --backup-dir /path/to/backups
```

### Options

| Flag | Default | Description |
|------|---------|-------------|
| `--backup-dir` | (required) | Path to the backup directory |
| `--concurrency` | 4 | Number of parallel clone operations |
| `--dry-run` | false | Print what would happen without making changes |

## Backup Format

Each repo is stored as `owner--repo.zip` (double dash separating owner from repo name) alongside an `owner--repo.sha` sidecar file containing the HEAD commit SHA.

## Restoring a Backup

```bash
unzip owner--repo.zip -d owner--repo.git
git clone owner--repo.git my-restored-repo
```

# git-backup

CLI tool to back up all your GitHub repositories as zipped mirror clones.

> **Looking for a backup tool? Use [gickup](https://github.com/cooperspencer/gickup) instead** ([gickup.dev](https://gickup.dev/)).
> gickup is better and more complete: it backs up from and mirrors to many Git hosts, and it is actively maintained.
>
> git-backup is a stop-gap I wrote for my own specific needs. It stores each GitHub repository as a zipped
> `git clone --mirror` with a sidecar file holding the HEAD SHA, skips repositories whose HEAD has not changed
> since the last run, keeps each backup in whatever folder I have sorted it into (new repositories land in `mirrors/`),
> and zips any loose repository folders it finds. If those details don't matter to you, gickup is the better choice.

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

## License

[MIT](LICENSE)

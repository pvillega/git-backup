# git-backup Design

## Purpose

CLI tool to back up all GitHub repositories (personal, org, forks) as zipped mirror clones, with smart sync against an existing backup directory.

## Tech Stack

- **Language:** Go
- **Approach:** Go orchestrator + shell out to native `git` CLI
- **Dependencies:** `google/go-github/v69`, `golang.org/x/oauth2`, Go standard library
- **Auth:** `GITHUB_TOKEN` environment variable

## CLI Interface

```
git-backup --backup-dir /path/to/backups [--concurrency 4] [--dry-run]
```

- `--backup-dir` (required): path to the backup directory
- `--concurrency` (default 4): parallel clone operations
- `--dry-run`: print what would happen without making changes

## Pipeline

```
1. FETCH REPO LIST
   GitHub API -> list all repos (owned + org + forked)

2. CLONE TO TEMP DIR
   For each repo: git clone --mirror -> <temp>/<owner--repo>.git
   (parallel with configurable concurrency)

3. EXTRACT HEAD SHA + ZIP
   For each clone: read HEAD SHA, zip the bare repo, write <owner--repo>.sha sidecar

4. SYNC WITH BACKUP DIR
   For each fresh zip, compare against backup dir (see Sync Logic below)

5. ZIP REMAINING UNZIPPED FOLDERS
   Any directory in backup dir that isn't a .zip -> zip it and remove the directory
   (preserves repos we no longer have access to)

6. CLEANUP
   Remove temp directory
```

## Naming Convention

Repos are named `owner--repo.zip` (double dash separating owner from repo name) to avoid collisions between orgs. Flat directory structure in the backup dir.

Sidecar files `owner--repo.sha` store the HEAD commit SHA alongside each zip for fast comparison.

## Sync Logic

For each `<owner--repo>.zip` in temp dir:

**Case A: `<owner--repo>.zip` exists in backup dir**
- Read SHA from `<owner--repo>.sha` sidecar (if exists)
- Compare with fresh clone SHA
- If match: skip (no change)
- If differ or no sidecar: replace backup zip and sidecar with fresh ones

**Case B: `<owner--repo>/` directory exists in backup dir (unzipped)**
- Try to find HEAD file (bare repo) or `.git/HEAD` (regular clone)
- If found: read HEAD SHA, compare with fresh clone
  - If same: zip the folder, write sidecar, remove folder (normalise to zip)
  - If different: remove folder, copy fresh zip + sidecar
- If no git data found: assume fresh is newer, remove folder, copy fresh zip + sidecar

**Case C: Nothing in backup dir for this repo**
- Copy fresh zip + sidecar to backup dir

**Case D: After sync, unzipped directories remaining with no matching fresh clone**
- These are repos we no longer have access to
- Zip each directory, remove the directory

## Backup Content

Full mirror clone (`git clone --mirror`). Preserves all branches, tags, and complete git history. Can be fully restored with `git clone --mirror <zip-contents> <new-path>`.

## Error Handling

- **Failed clones:** log error, continue with remaining repos, print summary at end
- **Rate limiting:** respect GitHub API rate limits via `google/go-github` built-in handling; git clone concurrency capped by `--concurrency` flag
- **Atomic writes:** write to `.tmp` then rename to prevent inconsistent state
- **Dry-run:** `--dry-run` prints planned actions without executing
- **Progress:** `[42/128] Cloning owner--repo...` style output

## Project Structure

```
git-backup/
  main.go        - CLI entry point, flag parsing
  go.mod
  go.sum
  github.go      - GitHub API: list repos, auth
  clone.go       - git clone --mirror, SHA extraction
  zipper.go      - zip/unzip operations
  sync.go        - sync logic (compare + update backup dir)
  config.go      - configuration (env vars, flags)
```

Flat structure, no nested packages.

## Scope Exclusions (YAGNI)

- No built-in scheduling (use cron externally)
- No metadata backup (issues, PRs, labels) - git data only
- No restore command (manual: unzip + git clone from bare repo)
- No GUI or web interface
- No notification system

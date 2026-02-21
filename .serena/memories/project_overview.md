# Project Overview: git-backup

## Purpose
CLI tool to back up all GitHub repositories (personal, org, forks) as zipped mirror clones with smart sync.

## Tech Stack
- **Language:** Go 1.25.6
- **Package:** Single `main` package (flat structure, no nested packages)
- **Dependencies:** `google/go-github/v69`, `golang.org/x/oauth2`, Go stdlib
- **Auth:** `GITHUB_TOKEN` environment variable
- **Binary:** `git-backup`

## Architecture
Go orchestrator that shells out to native `git` CLI for cloning. Pipeline-based:
1. Fetch repo list from GitHub API
2. Mirror clone repos to temp dir (parallel, semaphore-bounded)
3. Extract HEAD SHA, zip bare repos, write SHA sidecar files
4. Sync with backup dir (compare SHAs, copy/replace/skip)
5. Zip any remaining unzipped folders in backup dir
6. Cleanup temp dir

## File Structure
- `main.go` - Entry point, `run()`, `runPipeline()` orchestration
- `config.go` - `Config` struct, `parseConfig()` flag parsing
- `github.go` - `Repo` struct, `listRepos()` GitHub API calls
- `clone.go` - `mirrorClone()`, `mirrorCloneWithToken()`, `readHEADSHA()`
- `zipper.go` - `zipDirectory()`, `unzipToDirectory()`
- `sync.go` - `SyncAction` struct, `syncRepo()`, `zipRemainingFolders()`, `copyFile()`, `writeFileAtomic()`
- `naming.go` - `repoBackupName()`, `repoBackupZipName()`, `repoBackupSHAName()`
- `docs/plans/` - Design and implementation documents

## Naming Convention
Repos stored as `owner--repo.zip` (double dash separator) with `owner--repo.sha` sidecar files.

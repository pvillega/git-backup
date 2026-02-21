# git-backup Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go CLI tool that backs up all GitHub repositories as zipped mirror clones with smart sync against an existing backup directory.

**Architecture:** Go orchestrator that uses `google/go-github` for the GitHub API and shells out to native `git` for cloning. Pipeline: fetch repo list -> parallel mirror clone -> zip -> sync with backup dir -> cleanup.

**Tech Stack:** Go, google/go-github/v69, golang.org/x/oauth2, os/exec (git CLI), archive/zip, standard library

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `main.go`
- Create: `config.go`
- Create: `config_test.go`

**Step 1: Initialise Go module**

Run: `go mod init github.com/pvillega/git-backup`
Expected: `go.mod` created

**Step 2: Create minimal main.go**

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	return fmt.Errorf("not implemented")
}
```

**Step 3: Verify it compiles**

Run: `go build .`
Expected: compiles without error

**Step 4: Commit**

```bash
git add go.mod main.go
git commit -m "feat: scaffold Go project with main entry point"
```

---

### Task 2: Configuration

**Files:**
- Create: `config.go`
- Create: `config_test.go`

**Step 1: Write failing test for config parsing**

```go
package main

import (
	"testing"
)

func TestParseConfig_RequiresBackupDir(t *testing.T) {
	_, err := parseConfig([]string{})
	if err == nil {
		t.Fatal("expected error when --backup-dir missing")
	}
}

func TestParseConfig_ValidArgs(t *testing.T) {
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/backups"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BackupDir != "/tmp/backups" {
		t.Errorf("got backup dir %q, want /tmp/backups", cfg.BackupDir)
	}
	if cfg.Concurrency != 4 {
		t.Errorf("got concurrency %d, want default 4", cfg.Concurrency)
	}
	if cfg.DryRun != false {
		t.Error("dry run should default to false")
	}
}

func TestParseConfig_CustomConcurrency(t *testing.T) {
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/b", "--concurrency", "8"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Concurrency != 8 {
		t.Errorf("got concurrency %d, want 8", cfg.Concurrency)
	}
}

func TestParseConfig_DryRun(t *testing.T) {
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/b", "--dry-run"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.DryRun {
		t.Error("expected dry run to be true")
	}
}

func TestParseConfig_RequiresGitHubToken(t *testing.T) {
	// Temporarily unset GITHUB_TOKEN
	t.Setenv("GITHUB_TOKEN", "")
	_, err := parseConfig([]string{"--backup-dir", "/tmp/b"})
	if err == nil {
		t.Fatal("expected error when GITHUB_TOKEN is empty")
	}
}

func TestParseConfig_ReadsGitHubToken(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "ghp_testtoken123")
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/b"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.GitHubToken != "ghp_testtoken123" {
		t.Errorf("got token %q, want ghp_testtoken123", cfg.GitHubToken)
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run TestParseConfig -v`
Expected: FAIL - `parseConfig` not defined

**Step 3: Implement config.go**

```go
package main

import (
	"flag"
	"fmt"
	"os"
)

// Config holds the application configuration.
type Config struct {
	BackupDir   string
	Concurrency int
	DryRun      bool
	GitHubToken string
}

func parseConfig(args []string) (Config, error) {
	fs := flag.NewFlagSet("git-backup", flag.ContinueOnError)

	var cfg Config
	fs.StringVar(&cfg.BackupDir, "backup-dir", "", "path to the backup directory (required)")
	fs.IntVar(&cfg.Concurrency, "concurrency", 4, "number of parallel clone operations")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "print what would happen without making changes")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if cfg.BackupDir == "" {
		return Config{}, fmt.Errorf("--backup-dir is required")
	}

	cfg.GitHubToken = os.Getenv("GITHUB_TOKEN")
	if cfg.GitHubToken == "" {
		return Config{}, fmt.Errorf("GITHUB_TOKEN environment variable is required")
	}

	return cfg, nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run TestParseConfig -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add config.go config_test.go
git commit -m "feat: add config parsing with flags and env var"
```

---

### Task 3: GitHub API Client - List Repos

**Files:**
- Create: `github.go`
- Create: `github_test.go`

**Step 1: Add dependencies**

Run: `go get github.com/google/go-github/v69/github golang.org/x/oauth2`
Expected: dependencies added to go.mod

**Step 2: Write test for repo listing with a mock HTTP server**

`github_test.go`:
```go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListRepos_FetchesAllPages(t *testing.T) {
	page := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page++
		if r.URL.Path == "/user/repos" {
			var repos []map[string]interface{}
			if page == 1 {
				repos = []map[string]interface{}{
					{"full_name": "owner/repo1", "clone_url": "https://github.com/owner/repo1.git"},
				}
				w.Header().Set("Link", `<`+r.URL.Host+`/user/repos?page=2>; rel="next"`)
			} else {
				repos = []map[string]interface{}{
					{"full_name": "owner/repo2", "clone_url": "https://github.com/owner/repo2.git"},
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(repos)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	repos, err := listRepos(server.URL, "fake-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("got %d repos, want 2", len(repos))
	}
	if repos[0].FullName != "owner/repo1" {
		t.Errorf("got %q, want owner/repo1", repos[0].FullName)
	}
	if repos[1].FullName != "owner/repo2" {
		t.Errorf("got %q, want owner/repo2", repos[1].FullName)
	}
}

func TestListRepos_ReturnsCloneURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repos := []map[string]interface{}{
			{"full_name": "org/myrepo", "clone_url": "https://github.com/org/myrepo.git"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(repos)
	}))
	defer server.Close()

	repos, err := listRepos(server.URL, "fake-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repos[0].CloneURL != "https://github.com/org/myrepo.git" {
		t.Errorf("got clone URL %q, want https://github.com/org/myrepo.git", repos[0].CloneURL)
	}
}
```

**Step 3: Run tests to verify they fail**

Run: `go test -run TestListRepos -v`
Expected: FAIL - `listRepos` not defined

**Step 4: Implement github.go**

```go
package main

import (
	"context"
	"net/url"

	"github.com/google/go-github/v69/github"
	"golang.org/x/oauth2"
)

// Repo holds the information we need from a GitHub repository.
type Repo struct {
	FullName string // "owner/repo"
	CloneURL string // HTTPS clone URL
}

// listRepos fetches all repositories the authenticated user has access to.
// baseURL can be overridden for testing; pass "" to use the default GitHub API.
func listRepos(baseURL, token string) ([]Repo, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)
	if baseURL != "" {
		u, err := url.Parse(baseURL + "/")
		if err != nil {
			return nil, err
		}
		client.BaseURL = u
	}

	var allRepos []Repo
	opts := &github.RepositoryListOptions{
		Affiliation: "owner,collaborator,organization_member",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	for {
		repos, resp, err := client.Repositories.List(ctx, "", opts)
		if err != nil {
			return nil, err
		}
		for _, r := range repos {
			allRepos = append(allRepos, Repo{
				FullName: r.GetFullName(),
				CloneURL: r.GetCloneURL(),
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}
```

**Step 5: Run tests to verify they pass**

Run: `go test -run TestListRepos -v`
Expected: ALL PASS

**Step 6: Commit**

```bash
git add github.go github_test.go go.mod go.sum
git commit -m "feat: add GitHub API client to list all repos"
```

---

### Task 4: Naming Helper

**Files:**
- Create: `naming.go`
- Create: `naming_test.go`

**Step 1: Write failing tests**

```go
package main

import "testing"

func TestRepoBackupName(t *testing.T) {
	tests := []struct {
		fullName string
		want     string
	}{
		{"owner/repo", "owner--repo"},
		{"my-org/my-repo", "my-org--my-repo"},
		{"user/repo-name", "user--repo-name"},
	}
	for _, tt := range tests {
		got := repoBackupName(tt.fullName)
		if got != tt.want {
			t.Errorf("repoBackupName(%q) = %q, want %q", tt.fullName, got, tt.want)
		}
	}
}

func TestRepoBackupZipName(t *testing.T) {
	got := repoBackupZipName("owner/repo")
	if got != "owner--repo.zip" {
		t.Errorf("got %q, want owner--repo.zip", got)
	}
}

func TestRepoBackupSHAName(t *testing.T) {
	got := repoBackupSHAName("owner/repo")
	if got != "owner--repo.sha" {
		t.Errorf("got %q, want owner--repo.sha", got)
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run TestRepoBackup -v`
Expected: FAIL

**Step 3: Implement naming.go**

```go
package main

import "strings"

// repoBackupName converts "owner/repo" to "owner--repo".
func repoBackupName(fullName string) string {
	return strings.Replace(fullName, "/", "--", 1)
}

// repoBackupZipName returns "owner--repo.zip".
func repoBackupZipName(fullName string) string {
	return repoBackupName(fullName) + ".zip"
}

// repoBackupSHAName returns "owner--repo.sha".
func repoBackupSHAName(fullName string) string {
	return repoBackupName(fullName) + ".sha"
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run TestRepoBackup -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add naming.go naming_test.go
git commit -m "feat: add repo naming helpers (owner--repo format)"
```

---

### Task 5: Git Clone & SHA Extraction

**Files:**
- Create: `clone.go`
- Create: `clone_test.go`

These tests need a real `git` binary available. The tests create temporary git repos to clone from.

**Step 1: Write failing tests**

```go
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// createTestRepo creates a bare git repo with one commit and returns its path and HEAD SHA.
func createTestRepo(t *testing.T) (repoPath string, headSHA string) {
	t.Helper()

	workDir := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@test.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}

	run("init")
	testFile := filepath.Join(workDir, "README.md")
	if err := os.WriteFile(testFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "initial")
	sha := run("rev-parse", "HEAD")

	bareDir := t.TempDir()
	cmd := exec.Command("git", "clone", "--mirror", workDir, bareDir+"/repo.git")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("mirror clone failed: %v\n%s", err, out)
	}

	return bareDir + "/repo.git", sha
}

func TestMirrorClone(t *testing.T) {
	srcRepo, _ := createTestRepo(t)
	destDir := t.TempDir()
	destPath := filepath.Join(destDir, "cloned.git")

	err := mirrorClone(srcRepo, destPath)
	if err != nil {
		t.Fatalf("mirrorClone failed: %v", err)
	}

	// Verify it's a bare repo
	headFile := filepath.Join(destPath, "HEAD")
	if _, err := os.Stat(headFile); os.IsNotExist(err) {
		t.Error("HEAD file not found in cloned repo")
	}
}

func TestReadHEADSHA_BareRepo(t *testing.T) {
	srcRepo, expectedSHA := createTestRepo(t)

	sha, err := readHEADSHA(srcRepo)
	if err != nil {
		t.Fatalf("readHEADSHA failed: %v", err)
	}
	if sha != expectedSHA {
		t.Errorf("got SHA %q, want %q", sha, expectedSHA)
	}
}

func TestReadHEADSHA_RegularRepo(t *testing.T) {
	workDir := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@test.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init")
	testFile := filepath.Join(workDir, "file.txt")
	os.WriteFile(testFile, []byte("data"), 0644)
	run("add", ".")
	run("commit", "-m", "init")
	expectedSHA := run("rev-parse", "HEAD")

	sha, err := readHEADSHA(workDir)
	if err != nil {
		t.Fatalf("readHEADSHA failed: %v", err)
	}
	if sha != expectedSHA {
		t.Errorf("got %q, want %q", sha, expectedSHA)
	}
}

func TestReadHEADSHA_NoGitDir(t *testing.T) {
	dir := t.TempDir()
	_, err := readHEADSHA(dir)
	if err == nil {
		t.Error("expected error for non-git directory")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run "TestMirrorClone|TestReadHEADSHA" -v`
Expected: FAIL - functions not defined

**Step 3: Implement clone.go**

```go
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// mirrorClone runs git clone --mirror from src to dest.
func mirrorClone(cloneURL, destPath string) error {
	cmd := exec.Command("git", "clone", "--mirror", cloneURL, destPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git clone --mirror %s: %w\n%s", cloneURL, err, out)
	}
	return nil
}

// mirrorCloneWithToken embeds the token in the HTTPS clone URL for authentication.
func mirrorCloneWithToken(cloneURL, token, destPath string) error {
	authedURL := strings.Replace(cloneURL, "https://", "https://x-access-token:"+token+"@", 1)
	return mirrorClone(authedURL, destPath)
}

// readHEADSHA reads the HEAD commit SHA from a git repository (bare or regular).
// Returns an error if the directory is not a git repository.
func readHEADSHA(repoPath string) (string, error) {
	// Try using git rev-parse first (works for both bare and regular repos)
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(out)), nil
	}

	// Fall back: check if .git/HEAD exists (regular repo)
	gitDir := filepath.Join(repoPath, ".git")
	if _, statErr := os.Stat(gitDir); statErr == nil {
		cmd = exec.Command("git", "rev-parse", "HEAD")
		cmd.Dir = repoPath
		cmd.Env = append(os.Environ(), "GIT_DIR="+gitDir)
		out, err = cmd.Output()
		if err == nil {
			return strings.TrimSpace(string(out)), nil
		}
	}

	return "", fmt.Errorf("could not read HEAD SHA from %s: %w", repoPath, err)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run "TestMirrorClone|TestReadHEADSHA" -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add clone.go clone_test.go
git commit -m "feat: add git mirror clone and HEAD SHA extraction"
```

---

### Task 6: Zip/Unzip Operations

**Files:**
- Create: `zipper.go`
- Create: `zipper_test.go`

**Step 1: Write failing tests**

```go
package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestZipDirectory(t *testing.T) {
	srcDir := t.TempDir()
	// Create some test files
	os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("hello"), 0644)
	os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(srcDir, "subdir", "file2.txt"), []byte("world"), 0644)

	destZip := filepath.Join(t.TempDir(), "test.zip")
	err := zipDirectory(srcDir, destZip)
	if err != nil {
		t.Fatalf("zipDirectory failed: %v", err)
	}

	// Verify zip exists and contains expected files
	r, err := zip.OpenReader(destZip)
	if err != nil {
		t.Fatalf("failed to open zip: %v", err)
	}
	defer r.Close()

	names := make(map[string]bool)
	for _, f := range r.File {
		names[f.Name] = true
	}
	if !names["file1.txt"] {
		t.Error("missing file1.txt in zip")
	}
	if !names["subdir/file2.txt"] {
		t.Error("missing subdir/file2.txt in zip")
	}
}

func TestUnzipToDirectory(t *testing.T) {
	// Create a zip first
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "data.txt"), []byte("content"), 0644)
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	if err := zipDirectory(srcDir, zipPath); err != nil {
		t.Fatalf("setup zip failed: %v", err)
	}

	// Unzip it
	destDir := filepath.Join(t.TempDir(), "out")
	err := unzipToDirectory(zipPath, destDir)
	if err != nil {
		t.Fatalf("unzipToDirectory failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(destDir, "data.txt"))
	if err != nil {
		t.Fatalf("failed to read extracted file: %v", err)
	}
	if string(data) != "content" {
		t.Errorf("got %q, want 'content'", data)
	}
}

func TestZipDirectory_AtomicWrite(t *testing.T) {
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "f.txt"), []byte("ok"), 0644)

	destZip := filepath.Join(t.TempDir(), "atomic.zip")
	err := zipDirectory(srcDir, destZip)
	if err != nil {
		t.Fatalf("zipDirectory failed: %v", err)
	}

	// The final file should exist (not .tmp)
	if _, err := os.Stat(destZip); os.IsNotExist(err) {
		t.Error("final zip file does not exist")
	}
	// The .tmp file should not exist
	if _, err := os.Stat(destZip + ".tmp"); !os.IsNotExist(err) {
		t.Error(".tmp file should not remain")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run "TestZipDirectory|TestUnzipToDirectory" -v`
Expected: FAIL

**Step 3: Implement zipper.go**

```go
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// zipDirectory compresses srcDir into destZip. Uses atomic write (.tmp then rename).
func zipDirectory(srcDir, destZip string) error {
	tmpPath := destZip + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("create zip file: %w", err)
	}

	w := zip.NewWriter(f)
	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		// Normalise to forward slashes for zip
		rel = strings.ReplaceAll(rel, string(os.PathSeparator), "/")

		if info.IsDir() {
			_, err = w.Create(rel + "/")
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = rel
		header.Method = zip.Deflate

		writer, err := w.CreateHeader(header)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = io.Copy(writer, file)
		return err
	})
	if err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("zip walk: %w", err)
	}
	if err := w.Close(); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("close zip writer: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close file: %w", err)
	}

	return os.Rename(tmpPath, destZip)
}

// unzipToDirectory extracts zipPath into destDir.
func unzipToDirectory(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		target := filepath.Join(destDir, f.Name)
		// Guard against zip slip
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path in zip: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run "TestZipDirectory|TestUnzipToDirectory" -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add zipper.go zipper_test.go
git commit -m "feat: add zip/unzip operations with atomic writes"
```

---

### Task 7: Sync Logic

This is the core complexity. We'll test each case from the design doc.

**Files:**
- Create: `sync.go`
- Create: `sync_test.go`

**Step 1: Write failing tests for all sync cases**

`sync_test.go`:
```go
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// setupFreshBackup creates a temp dir with a zip + sha file simulating a fresh clone.
func setupFreshBackup(t *testing.T, name, sha string) string {
	t.Helper()
	dir := t.TempDir()
	// Create a dummy zip (just needs to be a valid file)
	dummyDir := t.TempDir()
	os.WriteFile(filepath.Join(dummyDir, "HEAD"), []byte(sha), 0644)
	zipPath := filepath.Join(dir, name+".zip")
	if err := zipDirectory(dummyDir, zipPath); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, name+".sha"), []byte(sha), 0644)
	return dir
}

func TestSyncRepo_CaseC_NewRepo(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "abc123")
	backupDir := t.TempDir()

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "copy" {
		t.Errorf("got action %q, want 'copy'", actions.Action)
	}

	// Verify zip was copied
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); os.IsNotExist(err) {
		t.Error("zip not copied to backup dir")
	}
	// Verify sha was copied
	data, _ := os.ReadFile(filepath.Join(backupDir, "owner--repo.sha"))
	if string(data) != "abc123" {
		t.Errorf("sha file content = %q, want abc123", data)
	}
}

func TestSyncRepo_CaseA_SameSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "abc123")
	backupDir := t.TempDir()
	// Pre-populate backup dir with same SHA
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(backupDir, "owner--repo.sha"), []byte("abc123"), 0644)

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "skip" {
		t.Errorf("got action %q, want 'skip'", actions.Action)
	}
}

func TestSyncRepo_CaseA_DifferentSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "def456")
	backupDir := t.TempDir()
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(backupDir, "owner--repo.sha"), []byte("abc123"), 0644)

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "replace" {
		t.Errorf("got action %q, want 'replace'", actions.Action)
	}
}

func TestSyncRepo_CaseA_NoSidecar(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "def456")
	backupDir := t.TempDir()
	// Zip exists but no .sha sidecar
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "replace" {
		t.Errorf("got action %q, want 'replace' (no sidecar means always replace)", actions.Action)
	}
}

func TestSyncRepo_CaseB_UnzippedFolder_DifferentSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "newsha")
	backupDir := t.TempDir()

	// Create an unzipped bare repo in backup dir with a different SHA
	repoDir := filepath.Join(backupDir, "owner--repo")
	os.MkdirAll(repoDir, 0755)
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=t@t.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=t@t.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	os.WriteFile(filepath.Join(repoDir, "f.txt"), []byte("old"), 0644)
	run("add", ".")
	run("commit", "-m", "old")

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "replace" {
		t.Errorf("got action %q, want 'replace'", actions.Action)
	}
	// Folder should be gone, zip should exist
	if _, err := os.Stat(repoDir); !os.IsNotExist(err) {
		t.Error("unzipped folder should have been removed")
	}
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); os.IsNotExist(err) {
		t.Error("zip should exist after replace")
	}
}

func TestSyncRepo_CaseB_NoGitData(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "newsha")
	backupDir := t.TempDir()

	// Plain directory with no git data
	repoDir := filepath.Join(backupDir, "owner--repo")
	os.MkdirAll(repoDir, 0755)
	os.WriteFile(filepath.Join(repoDir, "readme.txt"), []byte("hi"), 0644)

	actions, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "replace" {
		t.Errorf("got action %q, want 'replace' (no git data = assume fresh is newer)", actions.Action)
	}
}

func TestSyncRepo_DryRun(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "abc123")
	backupDir := t.TempDir()

	actions, err := syncRepo("owner--repo", freshDir, backupDir, true)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if actions.Action != "copy" {
		t.Errorf("got action %q, want 'copy'", actions.Action)
	}
	// In dry run, nothing should be copied
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); !os.IsNotExist(err) {
		t.Error("dry run should not copy files")
	}
}

func TestZipRemainingFolders(t *testing.T) {
	backupDir := t.TempDir()

	// Create a plain directory
	dir1 := filepath.Join(backupDir, "old-org--old-repo")
	os.MkdirAll(dir1, 0755)
	os.WriteFile(filepath.Join(dir1, "code.py"), []byte("print('hi')"), 0644)

	// Create a zip that should be untouched
	os.WriteFile(filepath.Join(backupDir, "other--repo.zip"), []byte("zipdata"), 0644)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}

	if len(zipped) != 1 || zipped[0] != "old-org--old-repo" {
		t.Errorf("got zipped=%v, want [old-org--old-repo]", zipped)
	}

	// Directory should be gone
	if _, err := os.Stat(dir1); !os.IsNotExist(err) {
		t.Error("directory should have been removed after zipping")
	}
	// Zip should exist
	if _, err := os.Stat(filepath.Join(backupDir, "old-org--old-repo.zip")); os.IsNotExist(err) {
		t.Error("zip should exist for previously unzipped folder")
	}

	// Existing zip should be untouched (still tiny placeholder)
	data, _ := os.ReadFile(filepath.Join(backupDir, "other--repo.zip"))
	if string(data) != "zipdata" {
		t.Error("existing zip should not be modified")
	}
}

func TestZipRemainingFolders_SkipsDotFiles(t *testing.T) {
	backupDir := t.TempDir()
	os.MkdirAll(filepath.Join(backupDir, ".hidden"), 0755)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}
	if len(zipped) != 0 {
		t.Errorf("should skip dot directories, got %v", zipped)
	}
}
```

Note: `TestSyncRepo_CaseB_UnzippedFolder_DifferentSHA` creates a real git repo to verify SHA comparison works with actual git data. The `strings` import is used by other test helpers; remove if unused after implementation.

**Step 2: Run tests to verify they fail**

Run: `go test -run "TestSyncRepo|TestZipRemaining" -v`
Expected: FAIL - functions not defined

**Step 3: Implement sync.go**

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SyncAction describes what was done for a repo during sync.
type SyncAction struct {
	Name   string // backup name (owner--repo)
	Action string // "skip", "copy", "replace"
	Reason string
}

// syncRepo synchronises a single repo from freshDir to backupDir.
func syncRepo(backupName, freshDir, backupDir string, dryRun bool) (SyncAction, error) {
	freshZip := filepath.Join(freshDir, backupName+".zip")
	freshSHA := filepath.Join(freshDir, backupName+".sha")
	backupZip := filepath.Join(backupDir, backupName+".zip")
	backupSHAFile := filepath.Join(backupDir, backupName+".sha")
	backupFolder := filepath.Join(backupDir, backupName)

	freshSHAData, err := os.ReadFile(freshSHA)
	if err != nil {
		return SyncAction{}, fmt.Errorf("read fresh SHA for %s: %w", backupName, err)
	}
	freshSHAStr := strings.TrimSpace(string(freshSHAData))

	// Case A: zip exists in backup dir
	if _, err := os.Stat(backupZip); err == nil {
		backupSHAData, sidecarErr := os.ReadFile(backupSHAFile)
		if sidecarErr == nil && strings.TrimSpace(string(backupSHAData)) == freshSHAStr {
			return SyncAction{Name: backupName, Action: "skip", Reason: "SHA matches"}, nil
		}
		// SHA differs or no sidecar
		if !dryRun {
			if err := copyFile(freshZip, backupZip); err != nil {
				return SyncAction{}, err
			}
			if err := os.WriteFile(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
				return SyncAction{}, err
			}
		}
		return SyncAction{Name: backupName, Action: "replace", Reason: "SHA changed"}, nil
	}

	// Case B: unzipped folder exists in backup dir
	if info, err := os.Stat(backupFolder); err == nil && info.IsDir() {
		existingSHA, shaErr := readHEADSHA(backupFolder)
		if shaErr == nil && existingSHA == freshSHAStr {
			// Same SHA: normalise to zip
			if !dryRun {
				if err := zipDirectory(backupFolder, backupZip); err != nil {
					return SyncAction{}, err
				}
				if err := os.WriteFile(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
					return SyncAction{}, err
				}
				if err := os.RemoveAll(backupFolder); err != nil {
					return SyncAction{}, err
				}
			}
			return SyncAction{Name: backupName, Action: "replace", Reason: "normalised unzipped folder to zip (same SHA)"}, nil
		}
		// Different SHA or no git data: replace
		if !dryRun {
			if err := os.RemoveAll(backupFolder); err != nil {
				return SyncAction{}, err
			}
			if err := copyFile(freshZip, backupZip); err != nil {
				return SyncAction{}, err
			}
			if err := os.WriteFile(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
				return SyncAction{}, err
			}
		}
		return SyncAction{Name: backupName, Action: "replace", Reason: "fresh clone is newer"}, nil
	}

	// Case C: nothing in backup dir
	if !dryRun {
		if err := copyFile(freshZip, backupZip); err != nil {
			return SyncAction{}, err
		}
		if err := os.WriteFile(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
			return SyncAction{}, err
		}
	}
	return SyncAction{Name: backupName, Action: "copy", Reason: "new repo"}, nil
}

// zipRemainingFolders zips any non-dot directories in backupDir that aren't already zips.
func zipRemainingFolders(backupDir string, dryRun bool) ([]string, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}

	var zipped []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		zipPath := filepath.Join(backupDir, name+".zip")
		if !dryRun {
			if err := zipDirectory(filepath.Join(backupDir, name), zipPath); err != nil {
				return zipped, fmt.Errorf("zip remaining folder %s: %w", name, err)
			}
			if err := os.RemoveAll(filepath.Join(backupDir, name)); err != nil {
				return zipped, err
			}
		}
		zipped = append(zipped, name)
	}
	return zipped, nil
}

// copyFile copies src to dst using atomic write.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmpDst := dst + ".tmp"
	if err := os.WriteFile(tmpDst, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpDst, dst)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run "TestSyncRepo|TestZipRemaining" -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add sync.go sync_test.go
git commit -m "feat: add sync logic with all cases (A/B/C/D) and dry-run"
```

---

### Task 8: Main Pipeline Orchestration

**Files:**
- Modify: `main.go`

This wires everything together: fetch repos, parallel clone, zip, sync, cleanup.

**Step 1: Write a test for the pipeline with mocked GitHub API**

Create `pipeline_test.go`:
```go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRunPipeline_EndToEnd(t *testing.T) {
	// Skip if git not available
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	// Create a real git repo to serve as source
	srcWork := t.TempDir()
	gitRun := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=t@t.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=t@t.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitRun(srcWork, "init")
	os.WriteFile(filepath.Join(srcWork, "README.md"), []byte("# Test"), 0644)
	gitRun(srcWork, "add", ".")
	gitRun(srcWork, "commit", "-m", "init")

	// Create bare repo to clone from (simulates GitHub)
	bareRepo := filepath.Join(t.TempDir(), "test-repo.git")
	cmd := exec.Command("git", "clone", "--bare", srcWork, bareRepo)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bare clone: %v\n%s", err, out)
	}

	// Mock GitHub API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repos := []map[string]interface{}{
			{"full_name": "testuser/test-repo", "clone_url": bareRepo},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(repos)
	}))
	defer server.Close()

	backupDir := t.TempDir()
	cfg := Config{
		BackupDir:   backupDir,
		Concurrency: 1,
		DryRun:      false,
		GitHubToken: "fake-token",
	}

	err := runPipeline(cfg, server.URL)
	if err != nil {
		t.Fatalf("runPipeline failed: %v", err)
	}

	// Verify backup was created
	zipPath := filepath.Join(backupDir, "testuser--test-repo.zip")
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		t.Error("backup zip not created")
	}
	shaPath := filepath.Join(backupDir, "testuser--test-repo.sha")
	if _, err := os.Stat(shaPath); os.IsNotExist(err) {
		t.Error("SHA sidecar not created")
	}
}

func TestRunPipeline_DryRun(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repos := []map[string]interface{}{}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(repos)
	}))
	defer server.Close()

	backupDir := t.TempDir()
	cfg := Config{
		BackupDir:   backupDir,
		Concurrency: 1,
		DryRun:      true,
		GitHubToken: "fake-token",
	}

	err := runPipeline(cfg, server.URL)
	if err != nil {
		t.Fatalf("runPipeline dry-run failed: %v", err)
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run TestRunPipeline -v`
Expected: FAIL - `runPipeline` not defined

**Step 3: Implement the pipeline in main.go**

Update `main.go`:
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		return err
	}
	return runPipeline(cfg, "")
}

// runPipeline executes the full backup pipeline.
// apiBaseURL can be overridden for testing; pass "" to use default GitHub API.
func runPipeline(cfg Config, apiBaseURL string) error {
	// Step 1: Fetch repo list
	fmt.Println("Fetching repository list...")
	repos, err := listRepos(apiBaseURL, cfg.GitHubToken)
	if err != nil {
		return fmt.Errorf("list repos: %w", err)
	}
	fmt.Printf("Found %d repositories\n", len(repos))

	if len(repos) == 0 {
		fmt.Println("No repositories to back up")
		return nil
	}

	// Create temp directory
	tempDir, err := os.MkdirTemp("", "git-backup-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Step 2 & 3: Clone + zip (parallel)
	type cloneResult struct {
		BackupName string
		Err        error
	}

	results := make([]cloneResult, len(repos))
	sem := make(chan struct{}, cfg.Concurrency)
	var wg sync.WaitGroup

	for i, repo := range repos {
		wg.Add(1)
		go func(idx int, r Repo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			backupName := repoBackupName(r.FullName)
			fmt.Printf("[%d/%d] Cloning %s...\n", idx+1, len(repos), r.FullName)

			cloneDest := filepath.Join(tempDir, backupName+".git")
			if err := mirrorCloneWithToken(r.CloneURL, cfg.GitHubToken, cloneDest); err != nil {
				results[idx] = cloneResult{BackupName: backupName, Err: err}
				return
			}

			// Read HEAD SHA
			sha, err := readHEADSHA(cloneDest)
			if err != nil {
				results[idx] = cloneResult{BackupName: backupName, Err: fmt.Errorf("read SHA: %w", err)}
				return
			}

			// Write SHA sidecar
			shaFile := filepath.Join(tempDir, backupName+".sha")
			if err := os.WriteFile(shaFile, []byte(sha), 0644); err != nil {
				results[idx] = cloneResult{BackupName: backupName, Err: err}
				return
			}

			// Zip the bare repo
			zipDest := filepath.Join(tempDir, backupName+".zip")
			if err := zipDirectory(cloneDest, zipDest); err != nil {
				results[idx] = cloneResult{BackupName: backupName, Err: fmt.Errorf("zip: %w", err)}
				return
			}

			// Remove the .git directory (no longer needed)
			os.RemoveAll(cloneDest)
			results[idx] = cloneResult{BackupName: backupName}
		}(i, repo)
	}
	wg.Wait()

	// Collect errors
	var failures []string
	var successNames []string
	for _, r := range results {
		if r.Err != nil {
			failures = append(failures, fmt.Sprintf("  %s: %v", r.BackupName, r.Err))
		} else if r.BackupName != "" {
			successNames = append(successNames, r.BackupName)
		}
	}

	// Ensure backup dir exists
	if err := os.MkdirAll(cfg.BackupDir, 0755); err != nil {
		return fmt.Errorf("create backup dir: %w", err)
	}

	// Step 4: Sync
	fmt.Println("\nSyncing with backup directory...")
	var syncActions []SyncAction
	for _, name := range successNames {
		action, err := syncRepo(name, tempDir, cfg.BackupDir, cfg.DryRun)
		if err != nil {
			failures = append(failures, fmt.Sprintf("  sync %s: %v", name, err))
			continue
		}
		syncActions = append(syncActions, action)
		prefix := "  "
		if cfg.DryRun {
			prefix = "  [DRY RUN] "
		}
		fmt.Printf("%s%s: %s (%s)\n", prefix, action.Name, action.Action, action.Reason)
	}

	// Step 5: Zip remaining unzipped folders
	fmt.Println("\nChecking for unzipped folders in backup directory...")
	zipped, err := zipRemainingFolders(cfg.BackupDir, cfg.DryRun)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: error zipping remaining folders: %v\n", err)
	}
	for _, name := range zipped {
		prefix := "  "
		if cfg.DryRun {
			prefix = "  [DRY RUN] "
		}
		fmt.Printf("%sZipped remaining folder: %s\n", prefix, name)
	}

	// Summary
	fmt.Println("\n--- Summary ---")
	skipped := 0
	copied := 0
	replaced := 0
	for _, a := range syncActions {
		switch a.Action {
		case "skip":
			skipped++
		case "copy":
			copied++
		case "replace":
			replaced++
		}
	}
	fmt.Printf("Repos found: %d\n", len(repos))
	fmt.Printf("Cloned successfully: %d\n", len(successNames))
	fmt.Printf("Synced: %d copied, %d replaced, %d skipped\n", copied, replaced, skipped)
	fmt.Printf("Remaining folders zipped: %d\n", len(zipped))

	if len(failures) > 0 {
		fmt.Fprintf(os.Stderr, "\nFailures (%d):\n", len(failures))
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, f)
		}
		return fmt.Errorf("%d operations failed", len(failures))
	}

	return nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run TestRunPipeline -v -timeout 60s`
Expected: ALL PASS

**Step 5: Run all tests together**

Run: `go test ./... -v -timeout 120s`
Expected: ALL PASS

**Step 6: Commit**

```bash
git add main.go pipeline_test.go
git commit -m "feat: wire up full backup pipeline with parallel cloning"
```

---

### Task 9: Final Integration & README

**Files:**
- Modify: `main.go` (verify build)
- Create: `README.md`

**Step 1: Verify the full build**

Run: `go build -o git-backup .`
Expected: binary created without errors

**Step 2: Run all tests**

Run: `go test ./... -v -timeout 120s`
Expected: ALL PASS

**Step 3: Create README.md**

```markdown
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
```

**Step 4: Commit**

```bash
git add README.md
git commit -m "docs: add README with usage instructions"
```

---

### Task 10: Final Cleanup & Verify

**Step 1: Run go vet**

Run: `go vet ./...`
Expected: no issues

**Step 2: Run all tests one final time**

Run: `go test ./... -v -count=1 -timeout 120s`
Expected: ALL PASS

**Step 3: Verify binary works with --help (sort of)**

Run: `./git-backup 2>&1; echo "exit: $?"`
Expected: error about missing --backup-dir (exit code 1) - confirms flag parsing works

**Step 4: Final commit if any changes**

```bash
git add -A
git commit -m "chore: final cleanup"
```

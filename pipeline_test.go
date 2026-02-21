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

	// Mock GitHub API - return the bare repo as a "GitHub repo"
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

	// Verify backup was created in mirrors/ (default for new repos)
	zipPath := filepath.Join(backupDir, "mirrors", "testuser--test-repo.zip")
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		t.Error("backup zip not created")
	}
	shaPath := filepath.Join(backupDir, "mirrors", "testuser--test-repo.sha")
	if _, err := os.Stat(shaPath); os.IsNotExist(err) {
		t.Error("SHA sidecar not created")
	}
}

func TestRunPipeline_DryRun(t *testing.T) {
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

	// Mock GitHub API - return the bare repo as a "GitHub repo"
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
		DryRun:      true,
		GitHubToken: "fake-token",
	}

	err := runPipeline(cfg, server.URL)
	if err != nil {
		t.Fatalf("runPipeline dry-run failed: %v", err)
	}

	// Verify backup directory is empty - dry run should not create any files
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("failed to read backup dir: %v", err)
	}
	if len(entries) != 0 {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Errorf("dry-run should not create files in backup dir, but found: %v", names)
	}
}

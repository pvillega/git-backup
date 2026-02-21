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

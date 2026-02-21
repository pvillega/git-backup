package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// setupFreshBackup creates a temp dir with a zip + sha file simulating a fresh clone.
func setupFreshBackup(t *testing.T, name, sha string) string {
	t.Helper()
	dir := t.TempDir()
	// Create a dummy zip with a file inside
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

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "copy" {
		t.Errorf("got action %q, want 'copy'", action.Action)
	}
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); os.IsNotExist(err) {
		t.Error("zip not copied to backup dir")
	}
	data, _ := os.ReadFile(filepath.Join(backupDir, "owner--repo.sha"))
	if string(data) != "abc123" {
		t.Errorf("sha file content = %q, want abc123", data)
	}
}

func TestSyncRepo_CaseA_SameSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "abc123")
	backupDir := t.TempDir()
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(backupDir, "owner--repo.sha"), []byte("abc123"), 0644)

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "skip" {
		t.Errorf("got action %q, want 'skip'", action.Action)
	}
}

func TestSyncRepo_CaseA_DifferentSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "def456")
	backupDir := t.TempDir()
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(backupDir, "owner--repo.sha"), []byte("abc123"), 0644)

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "replace" {
		t.Errorf("got action %q, want 'replace'", action.Action)
	}
}

func TestSyncRepo_CaseA_NoSidecar(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "def456")
	backupDir := t.TempDir()
	os.WriteFile(filepath.Join(backupDir, "owner--repo.zip"), []byte("old"), 0644)

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "replace" {
		t.Errorf("got action %q, want 'replace' (no sidecar means always replace)", action.Action)
	}
}

func TestSyncRepo_CaseB_UnzippedFolder_DifferentSHA(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "newsha")
	backupDir := t.TempDir()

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

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "replace" {
		t.Errorf("got action %q, want 'replace'", action.Action)
	}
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

	repoDir := filepath.Join(backupDir, "owner--repo")
	os.MkdirAll(repoDir, 0755)
	os.WriteFile(filepath.Join(repoDir, "readme.txt"), []byte("hi"), 0644)

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "replace" {
		t.Errorf("got action %q, want 'replace' (no git data = assume fresh is newer)", action.Action)
	}
}

func TestSyncRepo_CaseB_UnzippedFolder_SameSHA(t *testing.T) {
	backupDir := t.TempDir()

	// First, create a real git repo so we can obtain its HEAD SHA.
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
	os.WriteFile(filepath.Join(repoDir, "f.txt"), []byte("content"), 0644)
	run("add", ".")
	run("commit", "-m", "init")

	// Read the actual SHA from the repo we just created.
	sha, err := readHEADSHA(repoDir)
	if err != nil {
		t.Fatalf("readHEADSHA: %v", err)
	}

	// Set up the fresh backup with the SAME SHA so the code hits the same-SHA path.
	freshDir := setupFreshBackup(t, "owner--repo", sha)

	action, err := syncRepo("owner--repo", freshDir, backupDir, false)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "replace" {
		t.Errorf("got action %q, want 'replace'", action.Action)
	}
	if action.Reason != "normalised unzipped folder to zip (same SHA)" {
		t.Errorf("got reason %q, want 'normalised unzipped folder to zip (same SHA)'", action.Reason)
	}
	// Folder should be removed.
	if _, err := os.Stat(repoDir); !os.IsNotExist(err) {
		t.Error("unzipped folder should have been removed")
	}
	// Zip should exist.
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); os.IsNotExist(err) {
		t.Error("zip should exist after normalisation")
	}
	// SHA sidecar should exist with correct content.
	data, err := os.ReadFile(filepath.Join(backupDir, "owner--repo.sha"))
	if err != nil {
		t.Fatalf("reading sha sidecar: %v", err)
	}
	if string(data) != sha {
		t.Errorf("sha sidecar content = %q, want %q", data, sha)
	}
}

func TestSyncRepo_DryRun(t *testing.T) {
	freshDir := setupFreshBackup(t, "owner--repo", "abc123")
	backupDir := t.TempDir()

	action, err := syncRepo("owner--repo", freshDir, backupDir, true)
	if err != nil {
		t.Fatalf("syncRepo failed: %v", err)
	}
	if action.Action != "copy" {
		t.Errorf("got action %q, want 'copy'", action.Action)
	}
	if _, err := os.Stat(filepath.Join(backupDir, "owner--repo.zip")); !os.IsNotExist(err) {
		t.Error("dry run should not copy files")
	}
}

func TestZipRemainingFolders(t *testing.T) {
	backupDir := t.TempDir()

	dir1 := filepath.Join(backupDir, "old-org--old-repo")
	os.MkdirAll(dir1, 0755)
	os.WriteFile(filepath.Join(dir1, "code.py"), []byte("print('hi')"), 0644)

	os.WriteFile(filepath.Join(backupDir, "other--repo.zip"), []byte("zipdata"), 0644)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}
	if len(zipped) != 1 || zipped[0] != "old-org--old-repo" {
		t.Errorf("got zipped=%v, want [old-org--old-repo]", zipped)
	}
	if _, err := os.Stat(dir1); !os.IsNotExist(err) {
		t.Error("directory should have been removed after zipping")
	}
	if _, err := os.Stat(filepath.Join(backupDir, "old-org--old-repo.zip")); os.IsNotExist(err) {
		t.Error("zip should exist for previously unzipped folder")
	}
	data, _ := os.ReadFile(filepath.Join(backupDir, "other--repo.zip"))
	if string(data) != "zipdata" {
		t.Error("existing zip should not be modified")
	}
}

func TestFindRepoInBackup_FoundAsZip(t *testing.T) {
	backupDir := t.TempDir()
	classDir := filepath.Join(backupDir, "go")
	os.MkdirAll(classDir, 0755)
	os.WriteFile(filepath.Join(classDir, "owner--repo.zip"), []byte("zip"), 0644)

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != classDir {
		t.Errorf("got %q, want %q", got, classDir)
	}
}

func TestFindRepoInBackup_FoundAsFolder(t *testing.T) {
	backupDir := t.TempDir()
	classDir := filepath.Join(backupDir, "itv")
	os.MkdirAll(filepath.Join(classDir, "owner--repo"), 0755)

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != classDir {
		t.Errorf("got %q, want %q", got, classDir)
	}
}

func TestFindRepoInBackup_NotFound(t *testing.T) {
	backupDir := t.TempDir()
	os.MkdirAll(filepath.Join(backupDir, "go"), 0755)

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

func TestFindRepoInBackup_SkipsHiddenDirs(t *testing.T) {
	backupDir := t.TempDir()
	hiddenDir := filepath.Join(backupDir, ".hidden")
	os.MkdirAll(hiddenDir, 0755)
	os.WriteFile(filepath.Join(hiddenDir, "owner--repo.zip"), []byte("zip"), 0644)

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty string (hidden dir should be skipped)", got)
	}
}

func TestFindRepoInBackup_SkipsFiles(t *testing.T) {
	backupDir := t.TempDir()
	os.WriteFile(filepath.Join(backupDir, "not-a-dir.txt"), []byte("hi"), 0644)

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

func TestFindRepoInBackup_EmptyBackupDir(t *testing.T) {
	backupDir := t.TempDir()

	got, err := findRepoInBackup("owner--repo", backupDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty string", got)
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

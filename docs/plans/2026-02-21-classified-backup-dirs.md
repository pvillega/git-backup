# Classified Backup Directory Support

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Support 2-level backup directory structure where repos are organized under classification folders (e.g., `go/owner--repo.zip`, `itv/owner--repo.zip`), with new repos defaulting to a `mirrors/` classification.

**Architecture:** Add a lookup function that searches all top-level classification folders in the backup dir for existing repos. Modify the pipeline to use this lookup: existing repos sync in their current classification folder, new repos go to `mirrors/`. Update `zipRemainingFolders` to descend into classification folders rather than treating top-level directories as repos. `syncRepo` itself remains unchanged -- it operates on a flat directory, and the caller resolves which classification folder to pass.

**Tech Stack:** Go stdlib (`os`, `path/filepath`, `strings`)

---

### Task 1: Add `findRepoInBackup` function

**Files:**
- Modify: `sync.go` (add new function after `zipRemainingFolders`)
- Modify: `sync_test.go` (add tests)

**Step 1: Write the failing tests**

Add to `sync_test.go`:

```go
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
```

**Step 2: Run tests to verify they fail**

Run: `go test -run TestFindRepoInBackup -v ./...`
Expected: FAIL -- `findRepoInBackup` undefined

**Step 3: Implement `findRepoInBackup`**

Add to `sync.go` after `zipRemainingFolders`:

```go
// findRepoInBackup searches all classification folders (top-level directories)
// in backupDir for a repo with the given backup name. Returns the path to the
// classification folder if found, or empty string if not found.
func findRepoInBackup(backupName, backupDir string) (string, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		classDir := filepath.Join(backupDir, entry.Name())
		if _, err := os.Stat(filepath.Join(classDir, backupName+".zip")); err == nil {
			return classDir, nil
		}
		if info, err := os.Stat(filepath.Join(classDir, backupName)); err == nil && info.IsDir() {
			return classDir, nil
		}
	}
	return "", nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run TestFindRepoInBackup -v ./...`
Expected: All PASS

**Step 5: Commit**

```bash
git add sync.go sync_test.go
git commit -m "feat: add findRepoInBackup to search classification folders"
```

---

### Task 2: Replace `zipRemainingFolders` with classified version

**Files:**
- Modify: `sync.go` (replace `zipRemainingFolders` body)
- Modify: `sync_test.go` (replace old tests with classified ones)

**Step 1: Write the failing tests**

Remove `TestZipRemainingFolders` and `TestZipRemainingFolders_SkipsDotFiles` from `sync_test.go`. Add:

```go
func TestZipRemainingFolders_ClassifiedStructure(t *testing.T) {
	backupDir := t.TempDir()

	// Classification folder with unzipped repo inside
	goDir := filepath.Join(backupDir, "go")
	os.MkdirAll(goDir, 0755)
	repoDir := filepath.Join(goDir, "owner--repo")
	os.MkdirAll(repoDir, 0755)
	os.WriteFile(filepath.Join(repoDir, "code.py"), []byte("print('hi')"), 0644)

	// Classification folder with already-zipped repo (should be untouched)
	itvDir := filepath.Join(backupDir, "itv")
	os.MkdirAll(itvDir, 0755)
	os.WriteFile(filepath.Join(itvDir, "other--repo.zip"), []byte("zipdata"), 0644)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}
	if len(zipped) != 1 || zipped[0] != "go/owner--repo" {
		t.Errorf("got zipped=%v, want [go/owner--repo]", zipped)
	}
	if _, err := os.Stat(repoDir); !os.IsNotExist(err) {
		t.Error("directory should have been removed after zipping")
	}
	if _, err := os.Stat(filepath.Join(goDir, "owner--repo.zip")); os.IsNotExist(err) {
		t.Error("zip should exist inside classification folder")
	}
	data, _ := os.ReadFile(filepath.Join(itvDir, "other--repo.zip"))
	if string(data) != "zipdata" {
		t.Error("existing zip should not be modified")
	}
}

func TestZipRemainingFolders_SkipsHiddenDirsClassified(t *testing.T) {
	backupDir := t.TempDir()

	// Hidden classification dir should be skipped
	hiddenDir := filepath.Join(backupDir, ".hidden")
	os.MkdirAll(filepath.Join(hiddenDir, "owner--repo"), 0755)
	os.WriteFile(filepath.Join(hiddenDir, "owner--repo", "file.txt"), []byte("hi"), 0644)

	// Hidden repo dir inside classification should be skipped
	goDir := filepath.Join(backupDir, "go")
	os.MkdirAll(filepath.Join(goDir, ".secret"), 0755)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}
	if len(zipped) != 0 {
		t.Errorf("got zipped=%v, want empty (hidden dirs should be skipped)", zipped)
	}
}

func TestZipRemainingFolders_MultipleClassifications(t *testing.T) {
	backupDir := t.TempDir()

	goDir := filepath.Join(backupDir, "go")
	os.MkdirAll(filepath.Join(goDir, "go-org--go-repo"), 0755)
	os.WriteFile(filepath.Join(goDir, "go-org--go-repo", "main.go"), []byte("package main"), 0644)

	mirrorsDir := filepath.Join(backupDir, "mirrors")
	os.MkdirAll(filepath.Join(mirrorsDir, "new-org--new-repo"), 0755)
	os.WriteFile(filepath.Join(mirrorsDir, "new-org--new-repo", "README"), []byte("hi"), 0644)

	zipped, err := zipRemainingFolders(backupDir, false)
	if err != nil {
		t.Fatalf("zipRemainingFolders failed: %v", err)
	}
	if len(zipped) != 2 {
		t.Fatalf("got %d zipped, want 2", len(zipped))
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test -run TestZipRemainingFolders -v ./...`
Expected: FAIL -- old flat-structure logic produces wrong results for classified structure

**Step 3: Replace `zipRemainingFolders` implementation**

Replace the body of `zipRemainingFolders` in `sync.go`:

```go
func zipRemainingFolders(backupDir string, dryRun bool) ([]string, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}

	var zipped []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		classDir := filepath.Join(backupDir, entry.Name())
		subEntries, err := os.ReadDir(classDir)
		if err != nil {
			return zipped, err
		}
		for _, sub := range subEntries {
			if !sub.IsDir() || strings.HasPrefix(sub.Name(), ".") {
				continue
			}
			name := sub.Name()
			folderPath := filepath.Join(classDir, name)
			zipPath := filepath.Join(classDir, name+".zip")
			if !dryRun {
				if err := zipDirectory(folderPath, zipPath); err != nil {
					return zipped, fmt.Errorf("zip remaining folder %s/%s: %w", entry.Name(), name, err)
				}
				if err := os.RemoveAll(folderPath); err != nil {
					return zipped, err
				}
			}
			zipped = append(zipped, entry.Name()+"/"+name)
		}
	}
	return zipped, nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test -run TestZipRemainingFolders -v ./...`
Expected: All PASS

**Step 5: Commit**

```bash
git add sync.go sync_test.go
git commit -m "feat: update zipRemainingFolders for classified directory structure"
```

---

### Task 3: Update `runPipeline` to use classified sync

**Files:**
- Modify: `main.go` (update sync loop in `runPipeline`)

**Step 1: Update the sync loop in `runPipeline`**

Find the Step 4 sync loop in `runPipeline` (`main.go:~130`). Replace:

```go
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
```

With:

```go
	// Step 4: Sync
	fmt.Println("\nSyncing with backup directory...")
	var syncActions []SyncAction
	for _, name := range successNames {
		targetDir, findErr := findRepoInBackup(name, cfg.BackupDir)
		if findErr != nil {
			failures = append(failures, fmt.Sprintf("  find %s: %v", name, findErr))
			continue
		}
		if targetDir == "" {
			targetDir = filepath.Join(cfg.BackupDir, "mirrors")
			if !cfg.DryRun {
				if err := os.MkdirAll(targetDir, 0755); err != nil {
					failures = append(failures, fmt.Sprintf("  mkdir mirrors for %s: %v", name, err))
					continue
				}
			}
		}
		action, err := syncRepo(name, tempDir, targetDir, cfg.DryRun)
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
```

**Step 2: Run full test suite**

Run: `go test -v ./...`
Expected: All PASS

**Step 3: Build to verify compilation**

Run: `go build -o git-backup .`
Expected: Binary builds successfully

**Step 4: Commit**

```bash
git add main.go
git commit -m "feat: use classified backup dirs with mirrors default for new repos"
```

---

### Task 4: Verify all tests pass and clean up

**Step 1: Run gofmt**

Run: `gofmt -w .`

**Step 2: Run go vet**

Run: `go vet ./...`
Expected: No issues

**Step 3: Run full test suite**

Run: `go test -v ./...`
Expected: All PASS

**Step 4: Build**

Run: `go build -o git-backup .`
Expected: Success

**Step 5: Final commit if any formatting changes**

```bash
git diff --quiet || (git add sync.go sync_test.go main.go && git commit -m "chore: format code")
```

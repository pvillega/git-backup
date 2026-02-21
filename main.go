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

	// Step 2 & 3: Clone + extract SHA + zip (parallel)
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

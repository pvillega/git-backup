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
		if !dryRun {
			if err := copyFile(freshZip, backupZip); err != nil {
				return SyncAction{}, err
			}
			if err := writeFileAtomic(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
				return SyncAction{}, err
			}
		}
		return SyncAction{Name: backupName, Action: "replace", Reason: "SHA changed"}, nil
	}

	// Case B: unzipped folder exists in backup dir
	if info, err := os.Stat(backupFolder); err == nil && info.IsDir() {
		existingSHA, shaErr := readHEADSHA(backupFolder)
		if shaErr == nil && existingSHA == freshSHAStr {
			if !dryRun {
				if err := zipDirectory(backupFolder, backupZip); err != nil {
					return SyncAction{}, err
				}
				if err := writeFileAtomic(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
					return SyncAction{}, err
				}
				if err := os.RemoveAll(backupFolder); err != nil {
					return SyncAction{}, err
				}
			}
			return SyncAction{Name: backupName, Action: "replace", Reason: "normalised unzipped folder to zip (same SHA)"}, nil
		}
		if !dryRun {
			if err := os.RemoveAll(backupFolder); err != nil {
				return SyncAction{}, err
			}
			if err := copyFile(freshZip, backupZip); err != nil {
				return SyncAction{}, err
			}
			if err := writeFileAtomic(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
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
		if err := writeFileAtomic(backupSHAFile, []byte(freshSHAStr), 0644); err != nil {
			return SyncAction{}, err
		}
	}
	return SyncAction{Name: backupName, Action: "copy", Reason: "new repo"}, nil
}

// zipRemainingFolders zips any non-dot repo directories inside classification folders in backupDir.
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
			displayName := entry.Name() + "/" + name
			folderPath := filepath.Join(classDir, name)
			zipPath := filepath.Join(classDir, name+".zip")
			if !dryRun {
				fmt.Printf("  Zipping %s...\n", displayName)
				if err := zipDirectory(folderPath, zipPath); err != nil {
					return zipped, fmt.Errorf("zip remaining folder %s: %w", displayName, err)
				}
				if err := os.RemoveAll(folderPath); err != nil {
					return zipped, err
				}
			}
			zipped = append(zipped, displayName)
		}
	}
	return zipped, nil
}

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

// copyFile copies src to dst using atomic write.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFileAtomic(dst, data, 0644)
}

// writeFileAtomic writes data to dst atomically by writing to a .tmp file then renaming.
func writeFileAtomic(dst string, data []byte, perm os.FileMode) error {
	tmpDst := dst + ".tmp"
	if err := os.WriteFile(tmpDst, data, perm); err != nil {
		return err
	}
	return os.Rename(tmpDst, dst)
}

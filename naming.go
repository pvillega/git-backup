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

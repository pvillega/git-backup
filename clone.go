package main

import (
	"fmt"
	"os/exec"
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
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("could not read HEAD SHA from %s: %w", repoPath, err)
	}
	return strings.TrimSpace(string(out)), nil
}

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

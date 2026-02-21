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
	t.Setenv("GITHUB_TOKEN", "ghp_test")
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
	t.Setenv("GITHUB_TOKEN", "ghp_test")
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/b", "--concurrency", "8"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Concurrency != 8 {
		t.Errorf("got concurrency %d, want 8", cfg.Concurrency)
	}
}

func TestParseConfig_DryRun(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "ghp_test")
	cfg, err := parseConfig([]string{"--backup-dir", "/tmp/b", "--dry-run"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.DryRun {
		t.Error("expected dry run to be true")
	}
}

func TestParseConfig_RequiresGitHubToken(t *testing.T) {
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

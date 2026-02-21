package main

import (
	"flag"
	"fmt"
	"os"
)

// Config holds the application configuration.
type Config struct {
	BackupDir   string
	Concurrency int
	DryRun      bool
	GitHubToken string
}

func parseConfig(args []string) (Config, error) {
	fs := flag.NewFlagSet("git-backup", flag.ContinueOnError)

	var cfg Config
	fs.StringVar(&cfg.BackupDir, "backup-dir", "", "path to the backup directory (required)")
	fs.IntVar(&cfg.Concurrency, "concurrency", 4, "number of parallel clone operations")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "print what would happen without making changes")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if cfg.BackupDir == "" {
		return Config{}, fmt.Errorf("--backup-dir is required")
	}

	cfg.GitHubToken = os.Getenv("GITHUB_TOKEN")
	if cfg.GitHubToken == "" {
		return Config{}, fmt.Errorf("GITHUB_TOKEN environment variable is required")
	}

	return cfg, nil
}

#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BINARY="$PROJECT_DIR/git-backup"
DEFAULT_BACKUP_DIR="$HOME/github-backups"

# Build if binary doesn't exist or source is newer
if [[ ! -f "$BINARY" ]] || [[ -n "$(find "$PROJECT_DIR" -name '*.go' -newer "$BINARY" 2>/dev/null)" ]]; then
    echo "Building git-backup..."
    (cd "$PROJECT_DIR" && go build -o git-backup .)
    echo "Build complete."
    echo ""
fi

# Check GITHUB_TOKEN
if [[ -z "${GITHUB_TOKEN:-}" ]]; then
    echo "Error: GITHUB_TOKEN environment variable is not set."
    echo ""
    echo "Create a token at: https://github.com/settings/tokens"
    echo "Required scope: repo"
    echo ""
    echo "Then run:"
    echo "  export GITHUB_TOKEN=ghp_your_token_here"
    echo "  $0 [backup-dir]"
    exit 1
fi

BACKUP_DIR="${1:-$DEFAULT_BACKUP_DIR}"

echo "=== DRY RUN ==="
echo "Backup directory: $BACKUP_DIR"
echo ""
echo "No files will be modified. Showing what would happen."
echo ""

exec "$BINARY" --backup-dir "$BACKUP_DIR" --dry-run

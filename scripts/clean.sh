#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "Cleaning build artefacts..."

# Remove compiled binary
if [[ -f "$PROJECT_DIR/git-backup" ]]; then
    rm "$PROJECT_DIR/git-backup"
    echo "  Removed: git-backup"
fi

# Remove Go test cache
go clean -testcache 2>/dev/null && echo "  Cleared: Go test cache"

# Remove any leftover temp directories from interrupted runs
CLEANED=0
for dir in /tmp/git-backup-*; do
    if [[ -d "$dir" ]]; then
        rm -rf "$dir"
        echo "  Removed: $dir"
        CLEANED=$((CLEANED + 1))
    fi
done

if [[ $CLEANED -gt 0 ]]; then
    echo "  Cleaned $CLEANED leftover temp directories"
fi

echo ""
echo "Done."

#!/usr/bin/env bash
set -euo pipefail

# Sort files from the mirrors subfolder into other subfolders based on repo name.
#
# Given a backup folder structure like:
#   backup-dir/
#     mirrors/          <- files here: org--repo.zip, org--repo.sha
#     subfolder-a/      <- contains some-org--repo.zip
#     subfolder-b/      <- contains other-org--repo.zip
#
# For each file in mirrors (org--repo.zip or org--repo.sha), extract the repo
# part from the name, then check if any sibling subfolder contains a .zip file
# whose name also matches that repo part. If so, move the mirrors file there.

BACKUP_DIR="${1:?Usage: $0 <backup-dir>}"
MIRRORS_DIR="$BACKUP_DIR/mirrors"

if [[ ! -d "$MIRRORS_DIR" ]]; then
    echo "Error: mirrors directory not found at $MIRRORS_DIR"
    exit 1
fi

# Extract the repo part from an org--repo.ext filename.
# e.g. "my-org--my-repo.zip" -> "my-repo"
get_repo_part() {
    local filename="$1"
    local base="${filename%.*}"      # strip extension: org--repo
    local repo="${base#*--}"         # strip everything up to first --: repo
    echo "$repo"
}

# Collect sibling subfolders (directories at same level as mirrors, excluding mirrors itself).
sibling_dirs=()
for dir in "$BACKUP_DIR"/*/; do
    dir="${dir%/}"  # strip trailing slash
    if [[ "$dir" != "$MIRRORS_DIR" ]] && [[ -d "$dir" ]]; then
        sibling_dirs+=("$dir")
    fi
done

if [[ ${#sibling_dirs[@]} -eq 0 ]]; then
    echo "No sibling subfolders found next to mirrors. Nothing to do."
    exit 0
fi

moved=0
skipped=0

# Process each file in mirrors.
for filepath in "$MIRRORS_DIR"/*; do
    [[ -f "$filepath" ]] || continue

    filename="$(basename "$filepath")"

    # Only process .zip and .sha files.
    case "$filename" in
        *--*.zip|*--*.sha) ;;
        *)
            echo "SKIP: $filename (unexpected format)"
            ((skipped++)) || true
            continue
            ;;
    esac

    repo_part="$(get_repo_part "$filename")"

    # Search sibling subfolders for a .zip file matching this repo part.
    target_dir=""
    for dir in "${sibling_dirs[@]}"; do
        # Look for any zip file in this dir whose repo part matches.
        for candidate in "$dir"/*.zip; do
            [[ -f "$candidate" ]] || continue
            candidate_repo="$(get_repo_part "$(basename "$candidate")")"
            if [[ "$candidate_repo" == "$repo_part" ]]; then
                target_dir="$dir"
                break 2
            fi
        done
    done

    if [[ -n "$target_dir" ]]; then
        echo "MOVE: $filename -> $(basename "$target_dir")/"
        mv "$filepath" "$target_dir/"
        ((moved++)) || true
    else
        ((skipped++)) || true
    fi
done

echo ""
echo "Done. Moved: $moved, Skipped/no-match: $skipped"

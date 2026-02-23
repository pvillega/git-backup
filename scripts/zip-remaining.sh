#!/usr/bin/env bash
#
# Zips all unzipped repo folders inside a backup directory.
#
# Structure expected:
#   backup-dir/
#     classification-dir/       (e.g. mirrors/, forks/, archived/)
#       repo-folder/            -> zipped to repo-folder.zip, then removed
#       repo-folder.zip         -> already zipped, skipped
#
# Usage: ./scripts/zip-remaining.sh /path/to/backup-dir
#
# If a folder fails to zip, the error is reported and the script continues.

set -euo pipefail

if [ $# -ne 1 ]; then
    echo "Usage: $0 <backup-dir>" >&2
    exit 1
fi

BACKUP_DIR="$1"

if [ ! -d "$BACKUP_DIR" ]; then
    echo "Error: '$BACKUP_DIR' is not a directory" >&2
    exit 1
fi

zipped=0
failed=0

for class_dir in "$BACKUP_DIR"/*/; do
    [ -d "$class_dir" ] || continue

    class_name="$(basename "$class_dir")"

    # Skip hidden directories
    [[ "$class_name" == .* ]] && continue

    for folder in "$class_dir"/*/; do
        [ -d "$folder" ] || continue

        name="$(basename "$folder")"

        # Skip hidden directories
        [[ "$name" == .* ]] && continue

        zip_path="${folder%/}.zip"
        tmp_path="${zip_path}.tmp"
        display_name="${class_name}/${name}"

        # Skip if already zipped
        if [ -f "$zip_path" ]; then
            continue
        fi

        echo "Zipping ${display_name}..."

        # Zip into a .tmp file first, then rename (atomic write)
        if (cd "$class_dir" && zip -r -q "$tmp_path" "$name"); then
            mv "$tmp_path" "$zip_path"
            rm -rf "$folder"
            zipped=$((zipped + 1))
        else
            echo "  FAILED to zip ${display_name}, skipping" >&2
            rm -f "$tmp_path"
            failed=$((failed + 1))
        fi
    done
done

echo ""
echo "Done. Zipped: ${zipped}, Failed: ${failed}"

if [ "$failed" -gt 0 ]; then
    exit 1
fi

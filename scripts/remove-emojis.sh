#!/usr/bin/env bash
# remove-emojis.sh
# Recursively remove emojis from all text files in a directory (Linux/macOS)

set -euo pipefail

# Usage: ./remove-emojis.sh [directory]
DIR="${1:-.}"

# Emoji removal regex (matches all characters outside BMP U+0000–U+FFFF)
# This effectively removes emojis, flags, and many pictograms
remove_emojis() {
	perl -CSD -pe 's/[\x{1F000}-\x{1FAFF}\x{1FC00}-\x{1FFFF}\x{2600}-\x{27BF}]//g'
}

# Find all regular files (excluding binaries)
find "$DIR" -type f | while read -r file; do
	# Skip non-text files (images, binaries, etc.)
	if file "$file" | grep -qE 'text|UTF-8'; then
		echo "Cleaning emojis from: $file"
		TMPFILE="$(mktemp)"
		remove_emojis <"$file" >"$TMPFILE" && mv "$TMPFILE" "$file"
	fi
done

echo "All emojis removed from text files in: $DIR"

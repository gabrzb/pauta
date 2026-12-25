#!/usr/bin/env bash
# Prints what CHANGELOG.md says about a tag's version, or fails if the tag can't be released.
set -euo pipefail
cd "$(dirname "$0")/.."

version="${1#v}"
final="${version%%-*}"
app="$(sed -n "s/^ *version: '\(.*\)',$/\1/p" client/mygo.config.ts)"
[ "$app" = "$final" ] || { echo "The tag says $final, but client/mygo.config.ts says $app." >&2; exit 1; }

title="$(grep -F "## [$final] - " CHANGELOG.md)" || { echo "CHANGELOG.md has no section for $final." >&2; exit 1; }
if [ "$version" = "$final" ] && ! [[ $title =~ [0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]; then
    echo "The section for $final in CHANGELOG.md needs its date." >&2
    exit 1
fi
awk -v start="## [$final] - " 'index($0, "## [") == 1 || /^\[.*\]: / { on = index($0, start) == 1; next } on' CHANGELOG.md

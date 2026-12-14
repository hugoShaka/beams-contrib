#!/usr/bin/env bash
# Usage: ./script.sh <github-pr-url>
# Run from a local clone of the PR repository.
set -euo pipefail

PR_URL="$1"

BASE=$(gh pr view "$PR_URL" --json baseRefName -q .baseRefName)
HEAD=$(gh pr view "$PR_URL" --json headRefName -q .headRefName)
git fetch origin "$BASE" "$HEAD"

BEAM_ID=$(tsh beams add -f json | jq -r .id)

bc git push --base="origin/$BASE" --target="origin/$HEAD" "$BEAM_ID"

tsh beams exec "$BEAM_ID" pi -p "Open code/ , and review all the ungrafted commits"

#!/usr/bin/env bash
# Checks judge-updater.sh's CI gate: only a commit with a successful ci-cd run
# on main may be deployed (audit finding judge-updater:main-head-unverified-root-deploy).
# Run: bash scripts/judge-updater.test.sh
set -euo pipefail
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
# shellcheck source=judge-updater.sh
source "$(dirname "$0")/judge-updater.sh"

printf '{"total_count": 1, "workflow_runs": [{"conclusion": "success"}]}' > "$dir/ok.json"
printf '{"total_count": 0, "workflow_runs": []}' > "$dir/none.json"

# Stand in for the GitHub API: curl prints the file named by $FAKE, or fails.
curl() { [ -f "$FAKE" ] && cat "$FAKE"; }

FAKE="$dir/ok.json" ci_passed abc123 || { echo "FAIL: passing commit refused"; exit 1; }
if FAKE="$dir/none.json" ci_passed abc123; then echo "FAIL: commit without a green run accepted"; exit 1; fi
if FAKE="$dir/missing.json" ci_passed abc123; then echo "FAIL: unreachable API treated as green"; exit 1; fi
echo "ok judge-updater CI gate"

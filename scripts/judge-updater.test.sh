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

# queue_busy: pending/active are lists, scheduled/retry are sorted sets in
# asynq; any task in any of them means busy, and an unreadable queue counts
# as busy too.
docker() {  # fake: docker exec <c> redis-cli -n <db> <CMD> <key>
    local cmd=$6 key=$7
    case "$cmd:$key" in
        "SMEMBERS:asynq:queues") printf '%s\n' judge contest-3 default ;;
        LLEN:asynq:\{judge\}:pending|LLEN:asynq:\{judge\}:active|ZCARD:asynq:\{judge\}:scheduled|ZCARD:asynq:\{judge\}:retry|\
        LLEN:asynq:\{contest-3\}:pending|LLEN:asynq:\{contest-3\}:active|ZCARD:asynq:\{contest-3\}:scheduled|ZCARD:asynq:\{contest-3\}:retry)
            printf '%s
' "${COUNTS[$key]:-0}" ;;
        *) echo "WRONGTYPE Operation against a key holding the wrong kind of value"; return 1 ;;
    esac
}
declare -A COUNTS=()
queue_busy && { echo "FAIL: empty queue reported busy"; exit 1; }
COUNTS=(["asynq:{judge}:retry"]=2)
queue_busy || { echo "FAIL: task in retry set not seen"; exit 1; }
COUNTS=(["asynq:{judge}:scheduled"]=1)
queue_busy || { echo "FAIL: task in scheduled set not seen"; exit 1; }
COUNTS=(["asynq:{contest-3}:active"]=1)
queue_busy || { echo "FAIL: task being graded on a contest queue not seen"; exit 1; }
COUNTS=()
docker() { return 1; }
queue_busy || { echo "FAIL: unreadable queue treated as empty"; exit 1; }
echo "ok judge-updater queue gate"

# judge_services: every v2_judge* service in the compose file, so adding a
# replica needs no updater change.
docker() { printf 'v2_backend
v2_judge
v2_judge2
v2_judge3
v2_web
v2_watchtower
'; }
[ "$(judge_services)" = "v2_judge v2_judge2 v2_judge3" ] || { echo "FAIL: judge_services = '$(judge_services)'"; exit 1; }
echo "ok judge-updater services"

# wait_ready: returns once each service's agent logged `judge "<name>" ready`,
# and gives up (status 1) after READY_TIMEOUT instead of hanging the update.
docker() {  # fake: compose ps -q <svc> -> cid; logs <cid> -> its log
    case "$1" in
        compose) echo "cid-${*: -1}" ;;
        logs) [ "${*: -1}" = cid-v2_judge ] && echo '2026/12/02 00:00:00 judge "Vit" ready' ;;
    esac
}
sleep() { :; }
READY_TIMEOUT=600 wait_ready now v2_judge || { echo "FAIL: ready judge not seen"; exit 1; }
SECONDS=0
if READY_TIMEOUT=0 wait_ready now v2_judge2 2>/dev/null; then echo "FAIL: never-ready judge reported ready"; exit 1; fi
echo "ok judge-updater wait_ready"

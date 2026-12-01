#!/usr/bin/env bash
#
# Auto-update the CLAOJ v2 judge agent on the box, but recreate the container
# ONLY when the asynq "judge" queue is empty, so a rebuild never interrupts a
# grade. Run from claoj-judge-updater.timer (see docs/deployment.md §10 and
# /root/claoj-v2/RUNBOOK.md).
#
# Watchtower is deliberately NOT used for the judge: its lifecycle hooks cannot
# veto an update (a failing pre-check only logs), and the agent image is built
# on the box rather than pulled from a registry.
#
# The judge source is a partial + sparse checkout of the public OJ-v2 repo, so
# only claoj-judge/ is downloaded — not the whole monorepo. This script itself
# is installed at a stable path (/root/claoj-v2/judge-updater.sh); re-copy it
# from scripts/ in the repo if it changes.
set -euo pipefail

GIT_REMOTE="${GIT_REMOTE:-https://github.com/CLAOJ/OJ-v2.git}"
SRC="${SRC:-/root/OJ-v2-src}"
COMPOSE="${COMPOSE:-/root/claoj-v2/docker-compose.yml}"
STATE="${STATE:-/root/claoj-v2/judge-agent.built-sha}"
IMAGE="${IMAGE:-claoj/claoj-judge-agent}"
TIERVNOJ_IMAGE="${TIERVNOJ_IMAGE:-judge-judge1}"
REDIS_CONTAINER="${REDIS_CONTAINER:-claoj_redis}"
REDIS_DB="${REDIS_DB:-2}"

GITHUB_RUNS_URL="${GITHUB_RUNS_URL:-https://api.github.com/repos/CLAOJ/OJ-v2/actions/workflows/ci-cd.yml/runs}"

log() { printf '%s judge-updater: %s\n' "$(date -Is)" "$*"; }

# ci_passed SHA: true only if a ci-cd run on main for exactly this commit
# succeeded (test-judge runs whenever claoj-judge/ changes). Anything else,
# including an unreachable API, means "not verified": we build and run this
# source as root, so never guess.
ci_passed() {
    local body
    body=$(curl -fsS --max-time 20 "$GITHUB_RUNS_URL?head_sha=$1&branch=main&status=success&per_page=1") || return 1
    printf '%s' "$body" | grep -Eq '"total_count": *[1-9]'
}

# queue_busy: true if any judge task is pending, active, scheduled or retrying,
# in the shared "judge" queue or any contest-<id> queue (asynq:queues lists
# them). In asynq pending/active are lists and scheduled/retry are sorted sets.
# An unreadable queue counts as busy — never guess.
queue_busy() {
    local queues queue q cmd n busy=0
    queues=$(docker exec "$REDIS_CONTAINER" redis-cli -n "$REDIS_DB" SMEMBERS asynq:queues) || {
        log "cannot list asynq queues"
        return 0
    }
    for queue in judge $(grep -E '^contest-[0-9]+$' <<<"$queues" || true); do
        for q in pending:LLEN active:LLEN scheduled:ZCARD retry:ZCARD; do
            cmd=${q#*:} q=${q%%:*}
            n=$(docker exec "$REDIS_CONTAINER" redis-cli -n "$REDIS_DB" "$cmd" "asynq:{$queue}:$q") && [[ $n =~ ^[0-9]+$ ]] || {
                log "cannot read asynq:{$queue}:$q ($n)"
                return 0
            }
            busy=$((busy + n))
        done
    done
    [ "$busy" -gt 0 ] && log "judge queues not empty ($busy tasks)"
    [ "$busy" -gt 0 ]
}

# judge_services: every agent built from this image (the v2_judge* services in
# the compose file). They are recreated together so no replica keeps running
# old code against a backend on a new task format.
judge_services() {
    docker compose -f "$COMPOSE" config --services | grep -E '^v2_judge[0-9]*$' | tr '\n' ' ' | sed 's/ $//'
}

# wait_ready SINCE SERVICE...: wait (up to READY_TIMEOUT s) until each service's
# agent logs `judge "<name>" ready` after SINCE, i.e. finished its self-test.
wait_ready() {
    local since=$1 svc cid end=$((SECONDS + ${READY_TIMEOUT:-600}))
    shift
    for svc in "$@"; do
        cid=$(docker compose -f "$COMPOSE" ps -q "$svc")
        until docker logs --since "$since" "$cid" 2>&1 | grep -q '" ready$'; do
            if [ "$SECONDS" -ge "$end" ]; then
                log "$svc not ready after ${READY_TIMEOUT:-600}s; continuing"
                return 1
            fi
            sleep 5
        done
    done
}

# Sourced (by judge-updater.test.sh): only define the functions.
[ "${BASH_SOURCE[0]}" = "$0" ] || return 0

# 1. Latest judge source (sparse: only what the build needs).
if [ ! -d "$SRC/.git" ]; then
    log "cloning $GIT_REMOTE (sparse: claoj-judge) into $SRC"
    git clone --depth 1 --filter=blob:none --sparse "$GIT_REMOTE" "$SRC"
    git -C "$SRC" sparse-checkout set claoj-judge
else
    git -C "$SRC" fetch --depth 1 origin main
    git -C "$SRC" reset --hard FETCH_HEAD
fi

sha=$(git -C "$SRC" rev-parse HEAD:claoj-judge)
if [ -f "$STATE" ] && [ "$(cat "$STATE")" = "$sha" ]; then
    exit 0  # already running this source
fi

# Deploy only a main commit whose CI passed, not whatever main HEAD is.
commit=$(git -C "$SRC" rev-parse HEAD)
if ! ci_passed "$commit"; then
    log "commit $commit has no successful ci-cd run on main (yet); not deploying"
    exit 0
fi

# 2. Build the new agent image. This never touches the running container.
log "building $IMAGE from judge source $sha"
docker build --build-arg "TIERVNOJ_IMAGE=$TIERVNOJ_IMAGE" -t "$IMAGE" "$SRC/claoj-judge"

# 3. Gate: recreate only when nothing is pending, active, scheduled or retrying.
if queue_busy; then
    log "image built, deferring recreate"
    exit 0
fi

# 4. Recreate BATCH at a time, each batch once the previous finished its
# self-test: every agent self-tests all executors on start, and 12 at once
# overloaded the box (compiles timed out and languages dropped out). The queue
# gate is re-checked per batch; if busy, stop here and let the next timer run
# finish (`up -d` leaves already-updated services alone).
image_id=$(docker image inspect -f '{{.Id}}' "$IMAGE")
services=()
for svc in ${JUDGE_SERVICES:-$(judge_services)}; do
    cid=$(docker compose -f "$COMPOSE" ps -q "$svc")
    [ -n "$cid" ] && [ "$(docker inspect -f '{{.Image}}' "$cid")" = "$image_id" ] && continue
    services+=("$svc")
done
BATCH="${BATCH:-3}"
for ((i = 0; i < ${#services[@]}; i += BATCH)); do
    batch=("${services[@]:i:BATCH}")
    if [ "$i" -gt 0 ] && queue_busy; then
        log "deferring ${services[*]:i}"
        exit 0
    fi
    log "recreating ${batch[*]}"
    since=$(date -Is)
    docker compose -f "$COMPOSE" up -d "${batch[@]}"
    wait_ready "$since" "${batch[@]}" || true
done
printf '%s\n' "$sha" > "$STATE"
log "${services[*]} updated to judge source $sha"
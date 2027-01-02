#!/usr/bin/env bash
# Local testing stack. See docs/local-testing.md.
set -euo pipefail
cd "$(dirname "$0")/.."

export WEB_PORT="${WEB_PORT:-3200}" API_PORT="${API_PORT:-8081}"
mkdir -p claoj/data # else Docker makes the mount point as root
dc() { docker compose -f docker-compose.dev.yml "$@"; }

usage() {
  cat <<'USAGE'
Usage: scripts/dev.sh <command>
  up       start the database, Redis and the API; seed mock data on first run
  web      run the web app on http://localhost:3200 (foreground)
  judge    start a judge, so submissions are graded (5 GB image)
  restart  rebuild and restart the API after a Go change
  reset    delete all local data and seed again
  test     run the Go and web test suites, the schema parity test and the web checks
  logs     follow the API log
  sql      open a MariaDB shell on the local database
  down     stop everything; the data is kept
USAGE
}

go_run() { dc run --rm --no-deps -T "$@"; }

run_tests() {
  local out pids=() names=() failed=0
  out=$(mktemp -d)
  [ -d claoj-web/node_modules ] || (cd claoj-web && npm ci)
  dc up -d --wait db
  start() { names+=("$1"); shift; "$@" >"$out/${names[-1]}.log" 2>&1 & pids+=($!); }
  start go go_run api sh -c 'go vet ./... && go test ./...'
  start parity go_run -e 'CLAOJ_DJANGO_DB_DSN=claoj:claoj_dev@tcp(db:3306)/claoj_dev?parseTime=true' \
    api go test -count=1 ./integration/ -run TestSchemaParity
  start locks go_run -e 'CONTRIBUTION_TEST_DSN=root:claoj_dev@tcp(db:3306)/' \
    api go test -count=1 ./contribution/
  start exams go_run -e 'EXAM_TEST_DSN=root:claoj_dev@tcp(db:3306)/' \
    api go test -count=1 ./api/v2 ./contest_format ./models -run "Exam|Held|Contest|Counted|WidenTestPoints"
  start web bash -c 'cd claoj-web && npm test -- --ci --maxWorkers=50%'
  start i18n bash -c 'cd claoj-web && npm run i18n:check'
  start types bash -c 'cd claoj-web && npx tsc --noEmit'
  start ui bash -c 'cd claoj-web && npm run ui:check'
  for i in "${!pids[@]}"; do
    if wait "${pids[$i]}"; then
      echo "ok    ${names[$i]}"
    elif [ "${names[$i]}" = ui ]; then # not in CI, and main has known hits
      echo "warn  ui: $(tail -n 1 "$out/ui.log")"
    else
      echo "FAIL  ${names[$i]}  (full log: $out/${names[$i]}.log)"
      tail -n 30 "$out/${names[$i]}.log"
      failed=1
    fi
  done
  return $failed
}

case "${1:-}" in
  up)
    dc up -d --wait db redis
    dc run --rm -T seed
    dc up -d --wait api
    echo "API: http://localhost:$API_PORT/api   next: scripts/dev.sh web"
    ;;
  web)
    cd claoj-web
    [ -d node_modules ] || npm ci
    # Exported, so they win over any .env.local.
    export NEXT_PUBLIC_API_URL="http://localhost:$API_PORT/api"
    export NEXT_PUBLIC_WS_URL="ws://localhost:$API_PORT/api/events"
    export API_URL_INTERNAL="$NEXT_PUBLIC_API_URL" SITE_URL="http://localhost:$WEB_PORT"
    exec npx next dev -H localhost -p "$WEB_PORT"
    ;;
  judge) dc --profile judge up -d judge ;;
  restart) dc up -d --wait --force-recreate --no-deps api ;;
  reset)
    dc --profile judge stop judge api
    dc up -d --wait db redis
    dc exec -T redis redis-cli flushall >/dev/null
    dc run --rm -T seed go run ./cmd/dev-seed -reset
    dc up -d --wait api
    ;;
  test) run_tests ;;
  logs) dc logs -f --tail 100 api ;;
  sql) dc exec db mariadb -uclaoj -pclaoj_dev claoj_dev ;;
  down) dc --profile judge down ;;
  *) usage; exit 2 ;;
esac

# OJ-v2 Deployment Guide

How to deploy the v2 stack (Go API + Next.js web) **alongside the existing v1
Django deployment**, against the **same production database**.

> **Schema changes:** when the API starts it creates and extends its own tables
> (`models.MigrateV2Owned`) and changes one column of v1:
> `judge_problemtestcase.points` becomes `DOUBLE`, so that a test can be worth a
> decimal number (`models.WidenTestPoints`). It does this once, waits at most 30
> seconds for a lock, and does not start when it fails. Nothing else of v1's
> schema changes; no code prevents it, so keep it that way in review.
>
> Before going back to an older API, which reads whole numbers only, this has to
> return no row:
> `SELECT dataset_id, id, points FROM judge_problemtestcase WHERE points <> ROUND(points);`
> v1 reads the column as a whole number too, so it cannot serve such a problem.

**Two deployment paths:** §§1–8 below cover v2 as a bare binary/systemd
service running alongside Django. §9 covers the verified alternative — v2 as
Docker Compose services inside v1's **existing** Compose project, which is
the path used for both local development and the `beta.claoj.edu.vn` staging
deploy. Both share the same DB/Redis guarantees above; pick whichever fits
your ops model.

---

## 1. Pre-flight

Before touching production:

1. **Back up the database.** The API changes the schema as described above, and you are about to run
   one additive provisioning script and add a new writer to a live DB.
   ```bash
   mysqldump --single-transaction --routines --triggers claoj > claoj-backup-$(date +%F).sql
   ```
2. **Confirm the schema-parity test passes against a copy of production.**
   Restore the dump into a scratch DB, apply `v2_runtime_tables.sql`, then:
   ```bash
   CLAOJ_DJANGO_DB_DSN="user:pass@tcp(scratch-host:3306)/claoj_copy?parseTime=true" \
     go test ./integration/ -run TestSchemaParity -v
   ```
   This must be green before you deploy. It is the single best guard against a
   schema drift between what v2 expects and what Django actually has.
3. **Decide the rollout.** v2 is purely additive and read-mostly; you can run it
   in parallel and route only a fraction of traffic (or only `/api/*` and the
   new web app) to it while v1 keeps serving. Nothing about v2 stops v1 working.

---

## 2. Provision the v2-only schema (once)

v2 keeps its bookkeeping out of MySQL where it can (refresh tokens, one-time
tokens, and the audit log live in **Redis**). What remains are additive tables
and columns Django never reads or writes. Apply them once:

```bash
# Review it first — it is idempotent (CREATE TABLE IF NOT EXISTS / ADD COLUMN
# IF NOT EXISTS) and safe to re-run.
less OJ-v2/scripts/v2_runtime_tables.sql
mysql -u <admin> -p claoj < OJ-v2/scripts/v2_runtime_tables.sql
```

Objects created (see `docs/schema-audit.md` §3 for the decision record):

| Object | Backs |
|--------|-------|
| `notification`, `notification_preference` | in-app notifications |
| `totp_device`, `backup_code` | TOTP 2FA |
| `oauth_user_link` | OAuth login linking |
| `oauth_client`, `oauth_grant`, `oauth_token`, `oauth_key` | "Sign in with CLAOJ" (created by the API at startup) |
| `moss_result` | MOSS plagiarism-check cache |
| `plagiarism_result` | Compare50 code-copy check results |
| `plagiarism_ai_reference` | AI submission detection reference solutions |
| `judge_commentrevision` | comment edit history |
| `judge_contestclarification` | contest Q&A |
| `judge_solution` + `is_official, valid_until, summary, language` | editorial solution fields |

If you ever decommission v1-era experimental tables, `scripts/cleanup_v2_tables.sql`
removes the retired ones — review before running.

**Apply `scripts/v2_runtime_tables.sql` before rolling out** a build that has the plagiarism check: without `plagiarism_result` and `plagiarism_ai_reference` the Code copy tab fails (a missing `plagiarism_ai_reference` only skips the AI check, with a `no_references_table` note).

Requires MySQL 8.0.29+ / MariaDB 10.3+ for `ADD COLUMN IF NOT EXISTS`.

---

## 3. Deploy the Go API

### 3.1 Build

```bash
cd OJ-v2/claoj
CGO_ENABLED=0 go build -o claoj-server .
```

Produces a single static binary. Ship it with a systemd unit or a container.

### 3.2 Configuration (environment)

v2 reads config from env vars (or an optional `.env`), with Docker-secret file
support. **Never commit secrets.** Minimum production set:

```dotenv
# Database — the SAME database Django uses
DATABASE_DSN=claoj:<MYSQL_PASSWORD>@tcp(<db-host>:3306)/claoj?charset=utf8mb4&parseTime=True&loc=UTC
# or supply components + a Docker secret file:
#   MYSQL_HOST, MYSQL_PORT, MYSQL_USER, MYSQL_DATABASE, MYSQL_PASSWORD_FILE

REDIS_ADDR=<redis-host>:6379
REDIS_DB=0                     # match/segregate from Django's Redis DBs as desired

SERVER_PORT=8081
SERVER_MODE=release            # sets Gin to release mode

# Secrets — generate fresh, do not reuse Django's:
SECRET_KEY=<openssl rand -base64 48>       # or SECRET_KEY_FILE=/run/secrets/...
JWT_SECRET_KEY=<openssl rand -base64 48>   # or JWT_SECRET_KEY_FILE=...

# Public origin of the web app — drives CORS allow-list AND cookie Secure/SameSite:
SITE_URL=https://beta.claoj.edu.vn

# Judges pull from the asynq queue in Redis and POST results to
# POST /internal/judge/event (Basic auth) — there is no judge listen port
# to open (see §5).

# Email (optional; set EMAIL_NO_REPLY=false and SMTP_* to actually send)
EMAIL_NO_REPLY=true
# Mailbox that gets every question asked in a contest ("off" for none)
# CONTEST_QUESTION_EMAIL=claoj.edu.vn@gmail.com
# Mailbox told of new tickets, cheating reports, suggestions and organization
# requests ("off" for none). Discord uses DISCORD_TICKET_WEBHOOK_URL.
# ADMIN_NOTICE_EMAIL=claoj.edu.vn@gmail.com

# OAuth (optional)
# OAUTH_GOOGLE_CLIENT_ID / _SECRET / _REDIRECT_URL / _ENABLED
# OAUTH_GITHUB_CLIENT_ID / _SECRET / _REDIRECT_URL / _ENABLED

# AI cheat review (optional; any OpenAI-compatible /chat/completions provider)
# COMPARE50_LLM_URL=<base URL, /chat/completions is appended>
# COMPARE50_LLM_KEY=<api key>                 # secret, keep it out of committed files
# COMPARE50_LLM_MODEL=<model>                 # reference generation; reviews too unless below
# COMPARE50_LLM_REVIEW_MODEL=<model>          # optional, model for reviews only
# COMPARE50_LLM_LANGUAGE=English              # answer language, e.g. Vietnamese
# COMPARE50_LLM_REVIEW_MAX_CHARS=400000       # prompt budget; bigger burst windows are chunked
# BURST_REF_MAX_PROBLEMS=5                    # problems an admin may pick for AI references
# Thinking is sent only as the reasoning_effort field: reviews "high", deep pair
# check "max", reference generation off or max ("off" is sent as "none").
```

**Security-critical settings:**

- `SITE_URL` **must** be the exact public HTTPS origin of the web app. It is the
  sole entry in the CORS allow-list, and it decides cookie flags: an
  `https://` origin makes auth cookies `Secure; SameSite=None` (required for the
  web app on a different subdomain). If `SITE_URL` is `http://`, cookies fall
  back to `SameSite=Lax` — **do not run production over plain HTTP.**
- The server **refuses to start** if `SECRET_KEY` is empty or the literal
  `changeme` — this is intentional.
- Prefer `*_FILE` env vars pointing at Docker/Kubernetes secrets over inline
  values.

### 3.3 Run

```bash
./claoj-server           # honours the env above
```

Behind nginx, proxy `/api/` and the events WebSocket to `:8081`:

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8081;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
location /api/events {          # WebSocket for live submission updates
    proxy_pass http://127.0.0.1:8081;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 86400;
}
```

---

## 4. Deploy the Next.js web app

### 4.1 Build

```bash
cd OJ-v2/claoj-web
npm ci
npm run build
```

Build-time / runtime env (`.env.production` or the process environment):

```dotenv
NEXT_PUBLIC_API_URL=https://beta.claoj.edu.vn/api
NEXT_PUBLIC_WS_URL=wss://beta.claoj.edu.vn/api/events
SITE_URL=https://beta.claoj.edu.vn
```

`NEXT_PUBLIC_*` values are inlined at build time — rebuild if they change.

### 4.2 Run

```bash
npm run start            # Next.js server, default :3000
```

Serve it behind the same nginx (or a CDN). Because the API and web share the
public origin (`beta.claoj.edu.vn` → `/api` to Go, everything else to Next),
cookies are first-party and CSRF/CORS "just work".

---

## 5. Judges

The v2 judge path is **pull-based** — there is no TCP bridge, no `BRIDGE_ADDR`
and no port 9997. The `claoj-judge` agent runs next to a local tiervnoj child,
pulls `judge_submission` tasks from the asynq queue `judge` in Redis, grades
them on the loopback child, and POSTs every result packet to the backend's
`POST /internal/judge/event` with HTTP Basic auth. Nothing dials a judge, so
the backend needs no judge-specific listener:

- Each judge needs a row in `judge_judge` with a matching `name` + `auth_key`
  (managed in Django admin); the agent sends them as Basic auth and the
  backend rejects unknown/blocked judges with `401`.
- With `JUDGE_ENROLL_KEY` (32+ characters, the same on the backend and the
  agents) a judge creates that row itself. Such a judge can also run on another
  server without the test data, which it downloads from
  `GET /internal/judge/problem/:code`: see
  [remote-judges.md](https://github.com/CLAOJ/claoj-judge/blob/main/docs/remote-judges.md).
- The judge host needs outbound access to Redis (`REDIS_ADDR`, on the **same
  `REDIS_DB`** as the backend) and to the backend (`BACKEND_URL`). The
  `/internal/judge/event` endpoint must never be exposed on the public nginx
  — the public edge proxies `/api/` only (see §9.6).
- The image is `ghcr.io/claoj/claoj-judge`, built by the CI of
  [CLAOJ/claoj-judge](https://github.com/CLAOJ/claoj-judge).

```bash
docker run -d --name claoj_judge --cap-add SYS_PTRACE \
  -v /srv/problems:/problems:ro \
  -e REDIS_ADDR=<redis-host>:6379 -e REDIS_DB=<same as the backend's REDIS_DB> \
  -e BACKEND_URL=http://<backend-host>:8081 \
  -e JUDGE_NAME=<judge_judge.name> -e JUDGE_KEY=<judge_judge.auth_key> \
  ghcr.io/claoj/claoj-judge
```

Verify: `GET /api/judges` lists the judge `online` (the backend's status
ticker writes it within ~30 s); a test submission
transitions `QU → P → G → D`.

---

## 6. Post-deploy smoke test

Run against the live deployment (read-only except the one test submission):

```bash
# public reads
for u in /api/problems /api/contests /api/users /api/stats/overall /api/judges; do
  curl -s -o /dev/null -w "$u %{http_code}\n" https://beta.claoj.edu.vn$u
done

# auth round-trip (a throwaway test account created in Django)
#  1. POST /api/auth/login  → sets access/refresh cookies
#  2. GET  /api/user/me     → 200 + plants csrf_token cookie
#  3. POST a mutation with X-CSRF-Token header → succeeds

# permission parity: grant judge.see_private_problem to the test user via a
# Django group, confirm a hidden problem becomes visible in v2 within ~60s,
# revoke it, confirm it 404s again.

# grading: submit to a known problem, confirm it reaches D/AC.
```

---

## 7. Rollback

v2 is additive, so rollback is low-risk:

- **Stop v2** (API + web). v1 Django is entirely unaffected — it never depended
  on v2, the v2-only tables, or Redis keys v2 owns.
- The `v2_runtime_tables.sql` objects can be left in place (Django ignores them)
  or removed with `cleanup_v2_tables.sql` if you want a clean teardown.
- No Django migration was applied, so there is nothing to reverse on the schema.

---

## 8. Operational notes

- **Redis usage:** v2 stores refresh-token families, password-reset/email-verify
  one-time tokens, the permission cache (`perm:v{N}:{user_id}`, 60s TTL), and a
  capped audit-log stream (`XADD audit:log MAXLEN ~100000`). Sizing is modest;
  use a dedicated Redis DB index (`REDIS_DB`) to keep it separate from Django's
  cache/celery if they share a server.
- **Permission cache:** changes made in Django admin propagate to v2 within the
  60s TTL. v2-side admin writes bump the version key for immediate invalidation.
  If you change permissions in Django and need instant effect in v2, wait out
  the TTL or flush the `perm:*` keys.
- **Sign in with CLAOJ** (guide for other sites:
  [`sign-in-with-claoj.md`](sign-in-with-claoj.md)) needs no setting of its own.
  `SITE_URL` is its issuer, so changing it breaks every registered site. The
  signing key is made on the first start and encrypted with `SECRET_KEY`; a new
  `SECRET_KEY` makes a new signing key. The firewall in front must let servers and
  `claoj-mcp`, which are not browsers, POST to `/api/oauth/token` and
  `/api/oauth/revoke` and GET `/api/oauth/userinfo`, `/api/oauth/keys` and
  `/api/oauth/.well-known/openid-configuration`.
- **Import from Polygon** (admin Problems page) needs no setting. A zip is sent in
  slices of at most 8 MiB, 1 GiB in all; unpacked it may hold 512 MiB and 20,000
  files and folders, with 10,000 tests and a `problem.xml` of 2 MiB. Two packages
  are read at a time; a third gets a 503 and can be sent again. Slices wait in
  `data/uploads/polygon~<user>_<id>`, and those left for a day are deleted at the
  next upload. Reading and creating are one request each, so they must end before
  the proxy's read timeout: about 300 MB of tests took 2.4 s to read and 12 s to
  create on a desktop computer.
- **Clock/timezone:** the DB uses `USE_TZ`; the DSN pins `loc=UTC`. Keep the Go
  host clock in sync (NTP) — contest timing and rating windows depend on it.
- **Monitoring:** v2 exposes Prometheus metrics at `/metrics` and a health probe
  at `/health`.
- **Two writers, one DB:** both Django and Go now write submissions, votes,
  participations, etc. All v2 writes use the same tables and column semantics as
  Django (verified by the parity test and the identity-handling rules in
  `docs/development.md` §7.1). There is no dual-write reconciliation to manage —
  it is one database with two application front-ends.

---

### Contribution points: see changes before a release

`claoj/cmd/contribution-report` lists every user whose total a new formula would change
(`username,stored,new,difference`, largest change first). It only reads. Run it from the version
to be released, against a copy of the production database:

```bash
cd claoj && go run ./cmd/contribution-report -dsn "user:pw@tcp(host:3306)/claoj" > report.csv
```

The copy needs the tables `suggestion` and `exam`: start the version to be released on it once if they
are missing.

The API applies the changes by itself when it starts.

## 9. Combined compose (v1+v2, one project)

Instead of the bare-binary flow in §§3–5, v2 can run as Docker Compose
services **inside v1's existing Compose project** (`name: claoj`), sharing
v1's `db`/`redis` containers by hostname instead of `127.0.0.1:<port>`. This
is the path validated end-to-end (Go build, web build, both judges grading,
Redis/DB isolation, same-origin auth) and is the recommended way to run v2
both locally and for the `beta.claoj.edu.vn` staging deploy — see
`docs/development.md` §§4–6 for the local walkthrough.

All commands below run from `CLAOJ/claoj-docker/claoj/` (a separate git repo
from `OJ-v2`; v1's own compose files are never edited). A single override,
`docker-compose.v2.yml`, adds five `claoj_v2_*` services and layers onto
either base file unchanged:

```bash
# Local — layers onto docker-compose.local.yml
docker compose -f docker-compose.local.yml -f docker-compose.v2.yml up -d

# Production — layers onto docker-compose.yml
docker compose -f docker-compose.yml -f docker-compose.v2.yml up -d
```

Local: v1 stays at `http://localhost:8080`; v2 comes up same-origin (web +
`/api` through `v2_nginx`) at **`http://localhost:8090`**. Both stacks serve
off the one shared database and Redis instance — nothing about v1 changes.

### 9.1 Services added

| Service | Container | Image | Role | Host port |
|---|---|---|---|---|
| `v2_backend` | `claoj_v2_backend` | `claoj/claoj-go` | Go API (`:8081`), internal only | none |
| `v2_web` | `claoj_v2_web` | `claoj/claoj-web` | Next.js (`:3000`), internal only | none |
| `v2_nginx` | `claoj_v2_nginx` | `nginx:alpine` | same-origin front: `/` → web, `/api` (+ `/api/events`) → backend | `127.0.0.1:${V2_HTTP_PORT:-8090}:80` — published in **both** local and prod |
| `v1_judge` | `claoj_v1_judge` | `claoj/judge-tiervnoj` | grades v1 submissions, dials `bridged:9999`, identity `Vịt Con` | none |
| `v2_judge` | `claoj_v2_judge` | `ghcr.io/claoj/claoj-judge` | grades v2 submissions — pulls asynq queue `judge` from Redis, POSTs results to `v2_backend:8081`, identity `Vịt Toàn Năng` | none |

`v2_nginx`'s port mapping in `docker-compose.v2.yml` isn't gated on which base
file you layer onto — it publishes `127.0.0.1:${V2_HTTP_PORT:-8090}:80`
either way. In prod that's loopback-only, so it is **not** externally
reachable (the public route is cloudflared → `claoj_v2_nginx` over the
internal `nginx` network, §9.3); it's still bound on the VPS's own loopback,
which is useful for debugging directly on the box (e.g. over an SSH tunnel)
without going through the tunnel.

Both judges run the same tiervnoj engine, but only `v1_judge` is the raw
`claoj/judge-tiervnoj` image dialing v1's `bridged`; `v2_judge` is the
`ghcr.io/claoj/claoj-judge` image, which wraps a private tiervnoj child and
pulls v2 work from Redis. Conflict isolation is by construction:

- **Database:** v2 adds tables of its own and `scripts/v2_runtime_tables.sql`
  from §2, and widens one column (see the top). Both apps write the same tables.
- **Redis:** v2 is pinned to **DB index 2** for everything it uses (permission
  cache, refresh/one-time tokens, audit-log stream, Asynq queue); v1's Django
  cache (DB 0) and Celery (DB 1) are untouched.
- **Judge dispatch:** v1's Django enqueues judge work to its TCP `bridged`
  (`:9999`/`:9998`), which dials judges; v2 has no bridge at all — `v2_judge`
  pulls the asynq `judge` queue from Redis (DB 2) and POSTs packets to
  `v2_backend:8081/internal/judge/event`, so the two stacks never share a
  judge socket or port.
- **Judge identities:** `v1_judge` and `v2_judge` authenticate as different
  `judge_judge` rows, so dispatch never crosses: a Django-created submission is
  always graded by `Vịt Con`, a Go-created one by `Vịt Toàn Năng`.

### 9.2 Env contract

Two gitignored env files under `CLAOJ/claoj-docker/claoj/` carry everything
that differs between local and prod — the override file itself never changes.

**`.env`** — read directly by `docker-compose.v2.yml` for interpolation:

| Var | Local | Prod |
|---|---|---|
| `CLAOJ_DATA` | `F:\Coding\CLAOJ\CLAOJ\claoj-data` | `/root/claoj-data` |
| `V2_HTTP_PORT` | `8090` | same var, default `8090` — also published on `127.0.0.1` on the VPS (see the `v2_nginx` note in §9.1: loopback-only, not externally reachable) |
| `V1_JUDGE_KEY` | `<judge_judge.auth_key for "Vịt Con">` | same, queried live from prod DB |
| `V2_JUDGE_KEY` | `<judge_judge.auth_key for "Vịt Toàn Năng">` | same, queried live from prod DB |

**`local/v2.local.env`** (local) / **`local/v2.prod.env`** (prod) — the
`v2_backend` container's env; which file is used follows which base compose
file you deploy against:

| Var | Local | Prod |
|---|---|---|
| `DATABASE_DSN` | `claoj:<pw>@tcp(db:3306)/claoj?charset=utf8mb4&parseTime=True&loc=UTC` (local snapshot creds) | same shape, live DSN + live creds |
| `REDIS_ADDR` | `redis:6379` | `redis:6379` |
| `REDIS_DB` | `2` | `2` |
| `SERVER_PORT` | `8081` | `8081` |
| `SECRET_KEY` / `JWT_SECRET_KEY` | fresh (`openssl rand -base64 48`) | fresh, distinct from local's |
| `SITE_URL` | `http://localhost:8090` | `https://beta.claoj.edu.vn` |

Never commit either file. Query the judge keys from `judge_judge` rather than
inventing them; generate fresh `SECRET_KEY`/`JWT_SECRET_KEY` per environment —
never reuse Django's, and never reuse local's in prod.

### 9.3 Production ingress (manual Cloudflare step)

v1's `cloudflared` container uses a token-based tunnel that's configured
remotely, not in compose — a new hostname is added in the dashboard, not in
a YAML file:

1. Cloudflare Zero Trust dashboard → the existing tunnel → **Public
   hostname** → add `beta.claoj.edu.vn` → service `http://claoj_v2_nginx:80`.
2. Add the corresponding DNS record.
3. v1's `claoj.edu.vn` route is untouched — this only adds a hostname.

`v2_nginx` already joins v1's `nginx` network (the same one `cloudflared`
sits on), so no extra network wiring is needed once the tunnel routes to it.
The prod nginx conf needs one change from the local one:

```nginx
# local/v2-nginx/conf.d/v2.conf — prod
server_name beta.claoj.edu.vn;   # the local conf uses `server_name _;`
```

### 9.4 Production bring-up and smoke test

v1's services (`db`, `redis`, `site`, `celery`, `bridged`, `wsevent`,
`nginx`, `cloudflared`) are already running on the VPS — start only the v2
services:

```bash
docker compose -f docker-compose.yml -f docker-compose.v2.yml up -d \
  v2_backend v2_web v2_nginx v2_judge
```

Add `v1_judge` too if this VPS should also grade v1 submissions with the
`claoj/judge-tiervnoj` image (v1's existing judge setup is otherwise
untouched by this deploy):

```bash
docker compose -f docker-compose.yml -f docker-compose.v2.yml up -d v1_judge
```

Then run the §6 smoke test against `https://beta.claoj.edu.vn` (public
reads, auth round-trip, permission parity, a graded submission).

### 9.5 Rollback

```bash
docker compose -f docker-compose.yml -f docker-compose.v2.yml \
  stop v2_backend v2_web v2_nginx v1_judge v2_judge
```

v1 is unaffected — it never depended on any v2 service, the v2-only tables,
or the Redis DB-2 keys. The additive tables can stay (Django ignores them) or
be removed with `cleanup_v2_tables.sql` per §7.

### 9.6 Production cutover gate (TCP bridge → pull queue)

Run this before/while switching to the pull-queue backend. The **pre-cutover**
backend is the last build that still writes judge tasks to the asynq queue
`critical` (`git show 05946a7:claoj/jobs/judge.go | sed -n '56p'`); the new backend worker
serves only `default`/`low` (`jobs/server.go`) and the agent pulls queue
`judge`, so **nothing consumes `critical` after the switch** — any task left
there is orphaned and its submission stays `QU` forever.

**Step 1 — drain asynq state across the switch.** Inspect every queue in the
v2 Redis DB (DB 2) before switching and record the output:

```bash
for q in critical default low judge; do
  echo "pending $q: $(docker exec claoj_redis redis-cli -n 2 LLEN "asynq:{$q}:pending")"
  for s in scheduled retry archived; do
    echo "$s $q: $(docker exec claoj_redis redis-cli -n 2 ZCARD "asynq:{$q}:$s")"
  done
done
```

- `critical` non-zero: let the **old** backend drain it naturally (it is still
  running and consuming that queue), or rejudge those submissions after the
  switch — `POST /api/admin/submission/<id>/rejudge` (they would otherwise be
  stranded `QU`).
- After the switch, re-check for any submission still stuck at `QU` and
  rejudge it (`curl -b cookies.txt -X POST https://beta.claoj.edu.vn/api/admin/submission/<id>/rejudge`,
  CSRF header per `docs/development.md` §7.2).
- **Rollback is symmetric:** the pre-cutover backend never serves the `judge`
  queue, so tasks sitting in `judge` at rollback time are stranded the same
  way — run the same inspection on the restored image and rejudge anything
  left.

**Step 2 — expect a hard kill on backend stop.** `claoj/main.go` has no
shutdown handler (`r.Run` runs until the process dies), so `docker stop` /
a Watchtower recreate hangs to SIGKILL after the grace period. This is
pre-existing (documented for the operator, not fixed on this branch): budget
`stop_grace_period` accordingly and expect an in-flight grade to be retried
by the agent, not drained.

**Step 3 — verify `/internal/judge/event` is NOT publicly reachable.** The
public nginx proxies `/api/` only. From **outside the VPS** (any other host),
record this as cutover evidence:

```bash
curl -s -o /dev/null -w '%{http_code}\n' --max-time 10 \
  https://beta.claoj.edu.vn/internal/judge/event
# pass: 404 (nginx falls through to the web app) or a timeout — FAIL: 2xx/401
# means the internal endpoint is exposed; fix the ingress before cutting over.
```

**Step 4 — pre-cutover verification gate (run these before switching).**
The local e2e run (Task 10) never exercised these three; run them on the live
stack and record the evidence in the cutover record:

- **Abort of a *queued* submission:** submit, and while it is still `QU`
  (before any judge picks it up) `POST /api/admin/submission/<id>/abort` →
  ends `AB`, and the asynq `judge` queue holds no `sub-<id>` task
  (`docker exec claoj_redis redis-cli -n 2 --scan --pattern 'asynq:{judge}:*'`
  shows nothing for that id).
- **AC/WA/CE/TLE attribution across both backends:** submit all four verdicts
  (a correct solution→AC (on `aplusb` the input is N then N pairs, so a one-line `print(sum(...))` is WA), `print(0)`→WA, `def (`→CE, `while True: pass`→TLE)
  to v1 (Django at `/`) and to v2 (`/api/.../submit`) and confirm each lands
  on its own stack's judge — v1 rows graded by the `Vịt Con` judge, v2 rows by
  `Vịt Toàn Năng`.
- **Explicit final `judge_submission` row assertions** for each fresh v2
  submission:

  ```sql
  SELECT id, status, result, judged_on_id FROM judge_submission WHERE id = <sid>;
  -- expect exactly one row: status D, the expected result, judged_on_id =
  -- the id of the "Vịt Toàn Năng" row in judge_judge.
  ```

---

## 10. CI/CD (automated build + beta deploy)

**Pipeline (`.github/workflows/ci-cd.yml`).** Push/PR to `dev` or `main` runs, per
changed path: backend `go vet` + `go test` (excluding `./integration`), web
`npm ci` + `npm test`. Web ESLint runs in a separate **advisory** `lint-web` job
(`continue-on-error`) — it surfaces findings as annotations but never blocks
publishing (the web app carries pre-existing lint debt to clean up over time).
**On `main` only**, each changed app whose tests passed is then built as a Docker
image and **pushed to GHCR** (`ghcr.io/claoj/claoj-go`, `ghcr.io/claoj/claoj-web`),
tagged `:latest` (moving) and `:sha-<short>` (immutable). On `dev`/PRs the image
is **not** built — those runs are tests only. CI authenticates to GHCR with the
built-in `GITHUB_TOKEN` — no secret to manage.

**Branch flow.** Develop on `dev` (CI validates, publishes nothing); merge to
`main` to publish and deploy.

**Auto-deploy.** On the VPS, `containrrr/watchtower` (in
`claoj-docker/claoj/docker-compose.watchtower.yml`, scope `claoj-v2`) polls GHCR
every ~120 s and recreates only `claoj_v2_backend` / `claoj_v2_web` when a new
`:latest` digest appears. The v1 stack and both judges are never touched.

**One-time VPS setup.** Give the box read access to the private packages:

    echo <READ_ONLY_PAT> | docker login ghcr.io -u <github-username> --password-stdin

The PAT needs only `read:packages`. This writes `/root/.docker/config.json`, which
Watchtower mounts read-only.

**nginx.** `v2_nginx` uses a Docker DNS `resolver` + variable upstreams so it keeps
serving through a backend/web recreate (no 502, no manual restart).

**Rollback.** `claoj-docker/claoj/scripts/rollback.sh backend sha-<short>` pins a
service to an immutable build (freezing Watchtower); `... backend latest` resumes
auto-updates.

**Judge updates (not Watchtower).** Watchtower cannot gate an update on the judge
queue (its lifecycle hooks never block an update, only log). Instead a systemd
timer runs `judge-updater.sh` every 5 min: it pulls `ghcr.io/claoj/claoj-judge:latest`
and recreates every `v2_judge*` service **only when the judge queues are empty**
(`judge` and every `contest-<id>`: `pending`/`active`/`scheduled`/`retry` all zero
on Redis DB 2), 3 at a time, waiting for each batch to log `ready`. A batch that
does not come up stops the rollout; a busy queue defers it to the next run. The
script and its units live in `deploy/` of
[CLAOJ/claoj-judge](https://github.com/CLAOJ/claoj-judge); on the host the script
is `/root/claoj-v2/judge-updater.sh`.

### 10.1 v2 nginx and the shared page cache

`claoj_v2_nginx` runs [`scripts/v2-nginx/v2.conf`](../scripts/v2-nginx/v2.conf),
mounted from `/root/claoj-v2/nginx-conf.d/v2.conf` on the claoj host. The repo
copy is the reference: edit it here, copy it to the host, then
`docker exec claoj_v2_nginx nginx -t && docker exec claoj_v2_nginx nginx -s reload`.

It keeps upstream connections alive (`upstream … resolve` + `keepalive`, so
nginx follows Watchtower's container recreates) and microcaches page HTML for
15 s:

- **Logged-out views** of any page are cached.
- **Logged-in views** are cached only for the pages in `map $uri $v2_public_page`:
  `/`, `/problems`, `/contests`, `/ratings`, `/users`, `/organizations` and
  `/problem|contest|user|post/<id>`. Everything else (submissions, admin,
  settings, sub-pages such as `/problem/<code>/print`) bypasses the cache.
- `$v2_logged_in` is part of the key, so logged-in and logged-out visitors get
  separate copies (the navbar differs).
- `$v2_occasions` is part of the key too. The root layout renders the site theme into
  the HTML, and a signed-in user may ask for the Vietnamese occasions on the site in
  English. The API keeps that choice in the `vn_occasions` cookie (set by
  `/api/user/me`), which the layout reads. **Deploy a `v2.conf` with this key before a
  web app that reads the cookie**; otherwise users share each other's look for 15 s.
- **`/login?next=…`** shares one copy for every `next`. nginx drops the query
  before Next.js sees it, because Next.js writes it into the HTML; the browser
  reads `next` from its own address bar.
- **Guest API reads** in `map … $v2_guest_api` are cached for 10 s. A request with
  a session cookie or an `Authorization` header always goes to the backend. Add
  an endpoint only if its guest answer depends on nothing but the URL and no
  page refetches it on live events. `Set-Cookie` is stripped from these
  responses so no visitor gets another's `csrf_token`.

The API also keeps some response bodies in Redis (`shared:*` keys,
`claoj/cache/shared.go`), for logged-in visitors too: the contest scoreboard
(2 s), the user ranking (10 s) and name styles (30 s). Permission checks still
run on every request; `cache.Forget` drops a group after an admin edit.

**Rule for that list:** a page may be on it only if its server render reads no
per-user data — no `cookies()` / `headers()` (other than the root layout's cookies,
which are in the key) and no cookie forwarding to the
API. Those pages fetch their data anonymously on the server and the client
query refetches the visitor's own view on mount (`initialData` with
`initialDataUpdatedAt: 0`), which is also how new problems, contests and
rating changes show up without waiting for the cache. Before adding a page,
check it with `grep -rn "next/headers" claoj-web/src`; a page that reads
cookies on the server would serve one visitor's data to others.

Server-rendered dates use the container's time zone (`TZ=Asia/Ho_Chi_Minh` in
`claoj-web/Dockerfile`); it must match visitors' browsers or React throws
hydration error #418 and discards the server HTML.

**After a deploy** the cache is emptied by
[`scripts/claoj-v2-cache-purge.service`](../scripts/claoj-v2-cache-purge.service),
which watches for `claoj_v2_web` starting; otherwise cached HTML would point at
the previous build's JS chunks for up to 15 s. Install it at
`/etc/systemd/system/` and run
`systemctl daemon-reload && systemctl enable --now claoj-v2-cache-purge`.
Empty the cache by hand with
`docker exec claoj_v2_nginx find /var/cache/nginx/v2 -type f -delete`.

## Judges and horizontal scaling (k3s / Docker Swarm)

Submissions are queued in Redis (asynq queue `judge`); `claoj-judge`
replicas pull from it and POST results to the backend's
`/internal/judge/event`. Nothing dials into a judge, so backend and judge
are both plain replicated services with the same shape on k3s and Swarm:

- `backend`: N replicas. Route only `/api/` to it from the
  public ingress/nginx; `/internal/` must stay cluster-internal.
- `judge`: M replicas of `ghcr.io/claoj/claoj-judge`, `SYS_PTRACE`, stop grace
  ≥ 30 s, env `REDIS_ADDR`, `REDIS_DB` (= backend's), `BACKEND_URL` (the
  backend Service), `JUDGE_NAME`, `JUDGE_KEY`. No Service or ports.
- `problems`: the single v1 problems folder, mounted read-only on judges.
  Multi-node: NFS-export it from the host that owns it.
- backend `/app/data` (v2 PDFs, and the files of suggestions in `suggestions/`): one shared RWX volume
  across backend replicas. Back it up; the files of waiting suggestions are nowhere else.
- The backend refuses to start without Redis.
- Scale judges with replicas; there is no per-judge admin step (all share one
  `judge_judge` row).

# v1 shutdown: cleanup inventory

Prepared 2026-11-30 for the December shutdown of v1 (old.claoj.edu.vn). Survey of the OJ-v2
code, the prod database (`claoj_db`) and the prod host. §0 and the batch-editing gap are fixed;
**v1 was shut down on 2026-12-01** (steps 1-3 of the suggested order, see the log at the end).
Steps 4-5 (code and schema cleanup) wait for a week of watching, until 2026-12-08 or later.

v1 already receives no traffic that matters: 0 submits through v1 since 2026-11-30 00:00 UTC vs 21
through v2; last v1 admin action 2026-11-27; last django-reversion revision 2026-11-29.

## 0. Fixed 2026-11-30 (live v2 bugs)

v1 fills these NOT NULL columns; v2's models didn't declare them, and MariaDB runs with
`STRICT_TRANS_TABLES`, so the insert failed exactly like `batch_dependencies` did (`2053619`).

| Column | Broke in v2 |
|---|---|
| `judge_profile.is_banned_from_problem_voting` | **every registration** (6 rejected sign-ups on 2026-11-30, none succeeded since 2026-11-29) |
| `judge_contest.tester_see_scoreboard`, `tester_see_submissions` | create / clone contest |
| `judge_organization.class_required` | create organization |
| `judge_profile_organizations.sort_value` | every org join (raw INSERTs and gorm `Association.Append`) |

Fixed in `fix(models): registration, contest/org creation and org joins failed on MariaDB`: the
columns are declared with `default:0`, org joins go through `models.AddOrganizationMember`, and
`models/schema_parity_test.go` holds a snapshot of prod's NOT NULL / no-default columns so a model
that misses one fails CI. Refresh the snapshot if the schema changes.

## 1. Host / infrastructure

Done 2026-12-01: `claoj_db`, `claoj_redis` and the edge (now `claoj_edge`) run from
`/root/claoj-v2/docker-compose.yml`, all on the v2 network; the v1 containers are stopped with
`restart=no`. The v1 compose project `/root/claoj-docker/claoj` still owns volume `claoj_media`
(v2 mounts it until §3's code goes), so **do not `docker compose down -v` it**.

| Container / data | Used by v2? | Action |
|---|---|---|
| `claoj_db` (bind `/root/claoj-data/database`) | yes, the only database | **done**: v2 compose service `db`, pinned `mariadb:12.1.2`, env in `/root/claoj-v2/mysql*.env` |
| `claoj_redis` (anonymous volume) | yes: judge queue, refresh tokens, audit log (Redis stream) | **done**: v2 compose service `redis`, pinned `redis:8.4.0-alpine`, data copied to named volume `claoj_v2_redis_data` |
| `claoj_nginx` + `/root/claoj-docker/claoj/nginx/certs` | yes: edge for claoj.edu.vn (`zz-beta.conf` → `claoj_v2_nginx`) | **done**: v2 compose service `edge` (`claoj_edge`, :80 only), config in `/root/claoj-v2/edge-conf.d/`; `old.claoj.edu.vn` and `beta.` 301 to claoj.edu.vn. The certs and the :443 listener only served `old.`, so they were not moved |
| `claoj_db_v1old`, `claoj_redis_v1old`, `claoj_nginx_v1old` | no (stopped, renamed, kept for rollback) | remove after the watch week, with the redis anonymous volume `9e1f8065…` |
| `/root/claoj-data/problems` | yes: judges read it, v2 backend now writes it | keep |
| volume `claoj_media` | yes: 648 statement PDFs via `/v1media` (see §3) | keep until PDFs are migrated |
| `claoj_site`, `claoj_celery`, `claoj_bridged`, `claoj_wsevent` | no (v2 has its own API, jobs, bridge, `/api/events` websocket) | stopped 2026-12-01; remove after the watch week |
| `claoj_mathoid`, `claoj_texoid`, `claoj_pdfoid` | no | stopped 2026-12-01; remove after the watch week |
| `claoj_judge1`, `claoj_judge_notify` (`/root/claoj-docker/judge`), and the long-exited `claoj_judge2`-`4`, `claoj_base`, `claoj_cloudflared` | no (v2 judges: `claoj_v2_judge*`) | stopped; remove after the watch week |
| volumes `claoj_assets`, `claoj_cache`, `claoj_contestdatacache`, `claoj_pdfcache`, `claoj_userdatacache`, `claoj_logs`, `claoj_problems` | no | archive if wanted, then remove |
| networks `claoj_db`, `claoj_site`, `claoj_nginx`, `claoj_judge` | no longer (v2 uses only its own `v2` network) | remove with the v1 containers |
| cron `r2-sync-v1media.sh` | mirrored v1 uploads to R2 | **done**: final sync ran, cron line removed |

## 2. v2 code to delete at shutdown (no data migration needed)

| Where | What it does for v1 | After shutdown |
|---|---|---|
| `bridge/watch.go`, `main.go:54` `WatchSubmissions` | polls `judge_submission` every 2 s to publish live events for submissions v1's judges grade | **deleted** on branch `v1-shutdown` |
| `jobs/judge_status.go` | only marks the `JUDGE_NAME` judges offline because `judge_judge` rows were shared | **done 2026-12-02**: `JUDGE_NAME` gone, all online judges tracked; `CONTEST1`-`CONTEST8` are live again as contest-only judges (`v2_judge5`..`v2_judge12`, routing in `judge_role`/`contest_judge`) |
| `JUDGE_NAME` in `/root/claoj-v2/docker-compose.yml` | the "(v2 only)" suffixes told v1 and v2 judges apart | **done 2026-12-01**: suffixes dropped (rows + env); v1's row 2 is now v2 judge `Vịt Con` (`v2_judge4`, key in `v2.judge4.env`), 4 v2 judges in all |
| `api/v2/admin/problem_data.go` `syncJudgeData` | updates `judge_problemdata.zipfile` so a later v1 save stays consistent | harmless; drop the update if `zipfile` is dropped |

## 3. Needs a data migration first

| Dependency | Size | Migration | Then delete |
|---|---|---|---|
| v1 2FA secrets in `judge_profile.totp_key`, encrypted with v1's `SECRET_KEY` (django-fernet-fields) | 3 users | **done 2026-12-01**: `cmd/migrate-v1-totp` created devices for users 2 and 48 (user 3 already had one) | `auth/totp.go` `V1TOTPSecret`/`fernetDecrypt`, the profile branch of `TOTPRequired`, the v1 branch of `TotpVerify`, `MigrateV1TOTP` + `cmd/migrate-v1-totp`, `V1_SECRET_KEY` in `v2.prod.env`, config field |
| Statement PDFs at `pdf_url = /pdf/<uuid>.pdf`, read from the `claoj_media` volume | 648 problems (11 others already v2-style) | **done**: already in the R2 private bucket at the same key (`storage.PDFKey`), `rclone check` 0 differences on 2026-12-01, so `pdf_url` stays as is and `/legacy-pdf` keeps resolving | `V1MediaRoot` config, `V1_MEDIA_ROOT` + `/v1media` mount in the compose, the v1 branch of `resolveStatementPDFPath`, `r2-sync-v1media.sh`. **Keep** `/legacy-pdf/:file` + the nginx `/pdf/` rewrite |
| Schema ownership: `db/ddl_guard.go` panics on any DDL because "Django migrations own the schema" | whole DB | adopt a migration tool for v2 (record a baseline from the current schema) | the DDL guard (or flip it to "only via migrations"); `django_migrations` table |

The schema change is the prerequisite for §0's durable fix (column defaults) and for §4.

## 4. Database cleanup (after an archive dump)

Tables v2 never references:

| Table | Rows | Size | Note |
|---|---|---|---|
| `reversion_version` | 116,900 | 94.7 MB | v1 admin edit history (django-reversion) |
| `reversion_revision` | 7,423 | 0.8 MB | 〃 |
| `django_session` | 27,608 | 13.8 MB | v1 logins; v2 uses tokens in Redis |
| `django_admin_log` | 2,805 | 0.5 MB | v1 admin actions; v2 audits to Redis |
| `django_migrations` | 218 | — | drop once v2 owns the schema |
| `impersonate_impersonationlog` | 120 | — | v2 logs impersonation in its audit log |
| `social_auth_*` (5 tables) | 0 | — | v2 has its own OAuth |
| `registration_supervisedregistrationprofile` | 0 | — | |
| `moss_result` | 0 | — | v2 has its own plagiarism tables |
| `judge_contest_spectators` | 0 | — | |
| `judge_contest_rate_exclude` | 1 | — | v1 feature v2 lacks, see §6 |
| `judge_judge_bak_split` | 12 | — | manual backup from the 2026-11-27 judge split |
| `judge_problempointsvote` | 0 | — | v1 point votes; v2 never had voting, admin screen removed 2026-12-02 |
| `registration_registrationprofile` | 5,699 | — | v1 sign-up activation keys; v2 uses email tokens, admin column removed 2026-12-02 |
| `judge_judge_problems` | — | — | v1 per-judge problem list; v2 routes by queue, editor removed 2026-12-02 |

Columns only v1 uses (v2 now writes 0 to the first four; drop them or give them a DB default):
`judge_profile.is_banned_from_problem_voting`, `judge_contest.tester_see_scoreboard`,
`judge_organization.class_required`, `judge_profile_organizations.sort_value`,
`judge_organizationrequest.request_class_id`. `judge_judge.tier` (v2 writes 1, never reads it; admin
field removed 2026-12-02). `judge_problemtestcase.batch_dependencies` is filled by
v2 now; it can get a `DEFAULT ''` instead.

## 5. Looks like v1 compatibility, but keep it

| Item | Why it stays |
|---|---|
| Django `pbkdf2_sha256` hashes (`auth/password.go`) | every existing password uses it; it's just the hash format |
| `auth_user`, `auth_group*`, `auth_permission`, `django_content_type`, `registration_registrationprofile` | v2's users, roles, permissions and email activation run on them |
| v1 problem-data format (`init.yml` + archive under `/root/claoj-data/problems`) | the DMOJ judges read it |
| Colon comment keys (`p:`, `s:`, `c:`, `b:`) | v2 writes them too; all rows use them |
| nginx v1-URL redirects (`/accounts/login`, `/src/<id>`, `/problem/<p>/submit`, …) and `/pdf/` → `/legacy-pdf` | old bookmarks and search results; review after 6-12 months of access logs |
| `/submission/:id/resubmit` | named after v1's URL but used by v2's problem page |
| Mathoid-style math in markdown (`claoj-web/src/lib/markdown.ts`) | renders content written in v1 |
| "v1 parity" comments across `api/v2/*` | behaviour v2 copies on purpose, not compatibility code |

## 6. v1 features v2 lacks (decide before shutdown)

Batched (subtask) test data is editable in v2 since 2026-11-30 (upload with "subtask points").

- Contest rating exclusion (`judge_contest_rate_exclude`, 1 row): v2 rating ignores it.
- Contest spectators (`judge_contest_spectators`, 0 rows).
- Admin edit history (`reversion_*`, 95 MB): no viewer in v2; archive the dump if history matters.

## Suggested order

1. ~~Migrate 2FA secrets and PDFs (§3).~~ Done 2026-12-01.
2. ~~Move `claoj_db`, `claoj_redis` (named volume) and the edge nginx into the v2 compose (§1).~~ Done 2026-12-01.
3. ~~Stop v1 containers~~ (done 2026-12-01); watch v2 until 2026-12-08.
4. Remove the code in §2 and §3 (**done**: watcher, v1 2FA reader,
   v1 PDF disk path, `V1_SECRET_KEY`/`V1_MEDIA_ROOT` config), deployed 2026-12-01 (`9ca4a21`);
   `V1_SECRET_KEY`, `V1_MEDIA_ROOT` and the `/v1media` mount are removed from prod. Remove the stopped v1 containers, networks and the redis anonymous volume (§1).
5. Adopt schema migrations, archive-dump, then drop the tables and columns in §4.

## Shutdown log, 2026-12-01

- Archive dump before any change: `/root/claoj-backups/claoj-pre-v1-shutdown-20261201.sql.gz`
  (139 MB, root-only). It can serve as §4's archive if nothing important changes before then.
- Cutover script: `/root/claoj-v2/v1-shutdown-cutover.sh`; compose before it:
  `/root/claoj-v2/docker-compose.yml.bak-v1-shutdown-20261201`. Downtime 23:22-23:24 (+07).
- Verified after: site, `/api/problems`, a v1-era PDF (302 to R2), `old.` → 301, all 3 v2 judges
  online and pulling from the new Redis, Redis key counts carried over.
- Fixed alongside: the admin "disable 2FA" action only cleared v1's profile fields, so it could not
  turn off a v2 device; it now also deletes `totp_device` + `backup_code`, and the admin views report
  `is_totp_enabled` from either source (`auth.TOTPRequired`).
- Rollback (only if needed during the watch week): `docker compose rm -sf db redis edge` in
  `/root/claoj-v2`, `docker rename` the `*_v1old` containers back, restore the `.bak` compose,
  `docker start` them and `docker compose up -d`. Redis writes since the cutover would be lost.

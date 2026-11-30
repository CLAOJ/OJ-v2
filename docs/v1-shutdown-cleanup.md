# v1 shutdown: cleanup inventory

Prepared 2026-11-30 for the December shutdown of v1 (old.claoj.edu.vn). Survey of the OJ-v2
code, the prod database (`claoj_db`) and the prod host. §0 and the batch-editing gap are fixed;
the rest waits for the shutdown.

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

The v1 compose project `/root/claoj-docker/claoj` also runs things v2 depends on. **Do not
`docker compose down` it as a whole.**

| Container / data | Used by v2? | Action |
|---|---|---|
| `claoj_db` (volume `claoj_database`) | yes, the only database | keep; move service into the v2 compose first |
| `claoj_redis` (**anonymous volume**) | yes: judge queue, refresh tokens, audit log (Redis stream) | keep; move into v2 compose with a **named** volume, copying `/data` across, or recreation loses the audit log and logs everyone out |
| `claoj_nginx` + `/root/claoj-docker/claoj/nginx/certs` | yes: TLS edge for claoj.edu.vn (`zz-beta.conf` → `claoj_v2_nginx`) | keep; move config + certs into v2's tree, drop the `old.claoj.edu.vn` servers |
| `/root/claoj-data/problems` | yes: judges read it, v2 backend now writes it | keep |
| volume `claoj_media` | yes: 648 statement PDFs via `/v1media` (see §3) | keep until PDFs are migrated |
| `claoj_site`, `claoj_celery`, `claoj_bridged`, `claoj_wsevent` | no (v2 has its own API, jobs, bridge, `/api/events` websocket) | remove |
| `claoj_mathoid`, `claoj_texoid`, `claoj_pdfoid` | no | remove |
| `claoj_judge1`, `claoj_judge_notify` (`/root/claoj-docker/judge`) | no (v2 judges: `claoj_v2_judge*`) | remove |
| volumes `claoj_assets`, `claoj_cache`, `claoj_contestdatacache`, `claoj_pdfcache`, `claoj_userdatacache`, `claoj_logs`, `claoj_problems` | no | archive if wanted, then remove |
| networks `claoj_db`, `claoj_site` (external in v2 compose) | v2 joins them to reach db/redis | replace with v2-owned networks once db/redis move |

## 2. v2 code to delete at shutdown (no data migration needed)

| Where | What it does for v1 | After shutdown |
|---|---|---|
| `bridge/watch.go`, `main.go:54` `WatchSubmissions` | polls `judge_submission` every 2 s to publish live events for submissions v1's judges grade | delete; v2's bridge publishes its own events |
| `jobs/judge_status.go` | only marks v2 judges offline because `judge_judge` rows are shared | simplify; delete row `Vịt Con (v1 only)` and the stale `CONTEST1`-`CONTEST8` rows |
| `JUDGE_NAME` in `/root/claoj-v2/docker-compose.yml` | the "(v2 only)" suffixes tell v1 and v2 judges apart | rename if wanted (judge rows + env together) |
| `api/v2/admin/problem_data.go` `syncJudgeData` | updates `judge_problemdata.zipfile` so a later v1 save stays consistent | harmless; drop the update if `zipfile` is dropped |

## 3. Needs a data migration first

| Dependency | Size | Migration | Then delete |
|---|---|---|---|
| v1 2FA secrets in `judge_profile.totp_key`, encrypted with v1's `SECRET_KEY` (django-fernet-fields) | 3 users | decrypt with `auth.V1TOTPSecret`, store as v2 TOTP devices | `auth/totp.go` `V1TOTPSecret`/`fernetDecrypt`, `V1_SECRET_KEY` in `v2.prod.env`, config field |
| Statement PDFs at `pdf_url = /pdf/<uuid>.pdf`, read from the `claoj_media` volume | 648 problems (11 others already v2-style) | copy `/v1media/pdf/*` into v2 storage, rewrite `pdf_url` | `V1MediaRoot` config, `/v1media` mount, the v1 branch of `resolveStatementPDFPath` (`api/v2/problem.go:456-470`). **Keep** `/legacy-pdf/:file` + the nginx `/pdf/` rewrite for old search links: store the old URL so the redirect still resolves |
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

Columns only v1 uses (v2 now writes 0 to the first four; drop them or give them a DB default):
`judge_profile.is_banned_from_problem_voting`, `judge_contest.tester_see_scoreboard`,
`judge_organization.class_required`, `judge_profile_organizations.sort_value`,
`judge_organizationrequest.request_class_id`. `judge_problemtestcase.batch_dependencies` is filled by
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

1. Migrate 2FA secrets and PDFs (§3).
2. Move `claoj_db`, `claoj_redis` (named volume) and the edge nginx + certs into the v2 compose (§1).
3. Stop v1 containers; watch v2 for a week.
4. Remove the code in §2 and §3.
5. Adopt schema migrations, archive-dump, then drop the tables and columns in §4.

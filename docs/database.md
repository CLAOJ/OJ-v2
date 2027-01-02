# OJ-v2 database schema

Reference for the MariaDB database behind claoj.edu.vn. Every table below is
documented from the Go GORM models in `claoj/` plus the two SQL scripts in
`scripts/` — nothing here is inferred from the running server.

## 1. Overview

| Item | Value |
|---|---|
| Engine | MariaDB (DB name `claoj`, container `claoj_db`, compose network `v2`) |
| Charset / engine | `utf8mb4` / `utf8mb4_unicode_ci`, `InnoDB` for all v2-owned tables |
| Origin | The schema is the retired v1 Django/DMOJ schema: `auth_*`, `django_*`, `judge_*`, plus a set of v2-only tables |
| Go ORM | GORM (`gorm.io/gorm`); models in `claoj/models/*.go` plus two models declared outside that package (`claoj/api/v2/auth/oauth_helpers.go`, `claoj/api/v2/comment.go`) |
| ID convention | Django-era tables use `BIGINT UNSIGNED AUTO_INCREMENT` ids (`BigAutoField`); v2 tables do the same |

### Table ownership

Two ownership classes, and the difference matters:

1. **Django-era tables** (`auth_*`, `django_*`, `judge_*` that map to a v1 Django
   model). The Go code reads and writes **rows** only — it never creates or
   alters the schema. Schema changes go through explicit, reviewed SQL in
   `scripts/` (`scripts/v2_runtime_tables.sql` to add, `scripts/cleanup_v2_tables.sql`
   to remove what the deleted v2 migrations had created). The DDL guard that
   enforced this in Go (`claoj/db/ddl_guard.go`) was deleted on 2026-12-01, so
   the invariant is now procedural. One exception: `models.WidenTestPoints`
   changes `judge_problemtestcase.points` to DOUBLE when the API starts.
2. **v2-owned tables**. AutoMigrated on API start by `models.MigrateV2Owned(db)`,
   scoped to `models.V2OwnedModels` (`claoj/models/v2_owned.go`):

   `rating_decay`, `user_streak`, `streak_freeze_grant`, `notification_preference`, `achievement`,
   `user_achievement`, `profile_featured_achievement`, `contest_registration`,
   `judge_role`, `contest_judge`, `user_restriction`,
   `user_restriction_baseline`, `burst_flag`, `lesson_course`, `lesson_stage`, `lesson`,
   `lesson_problem`, `lesson_course_enrollment`, `lesson_requirement`, `lesson_track`,
   `lesson_track_item`, `lesson_rating`, `user_image`, `user_preference`,
   `exam_category`, `exam`, `exam_problem`, `exam_slug`, `exam_suggestion_dismissal`,
   `exam_attempt`, `exam_attempt_problem`, `exam_held_submission`,
   `contest_mode`, `contest_participation_state`,
   `suggestion`, `suggestion_file`, `suggestion_event`, `suggestion_draft`,
   `admin_notice`, `organization_right`, `navigation_label`, `permission_group_setting`,
   `known_permission`, `permission_mark`,
   `organization_deputy`, `organization_setting`, `organization_post_ban`,
   `organization_ignored`, `organization_invitation`, `organization_dissolution`,
   `organization_closed`,
   `notification_subject`, `notification_event`, `contest_notice`, `contest_score_change`, `site_update`,
   `problem_solution`, `problem_solution_run`, `problem_solution_run_case`.

   A few other v2-only tables are **not** in that list and are provisioned only
   by `scripts/v2_runtime_tables.sql`: `notification`, `totp_device`,
   `backup_code`, `oauth_user_link`, `moss_result`, `plagiarism_result`,
   `plagiarism_ai_reference`, `profile_avatar`, `judge_commentrevision`,
   `judge_contestclarification`. Re-run that script when adding a column to any
   of them.

### DB shell

```bash
docker exec -i claoj_db sh -c 'mariadb -uroot -p"$MYSQL_ROOT_PASSWORD" claoj'
```

### How to read the tables below

Types are taken from the GORM tags; where `scripts/v2_runtime_tables.sql`
defines a table explicitly, its literal SQL type is used. The mapping used
throughout: `uint` → `BIGINT UNSIGNED`, `*uint` → nullable `BIGINT UNSIGNED`,
`int` → `INT`, `*int` → nullable `INT`, `int64` → `BIGINT`, `float64` → `DOUBLE`,
`bool` → `TINYINT(1)`, `time.Time` → `DATETIME(6)`, `type:date` → `DATE`,
`size:N` → `VARCHAR(N)`, `type:text` → `TEXT`, `type:longtext` → `LONGTEXT`.
`Null = Y` means the column is nullable; a `not null` GORM tag means `N`.
`Key/FK` shows PK / UQ (unique index) / IDX (plain index) and, for relation
fields, the table the foreign key points at. Relation-only Go fields (structs and
slices with `foreignKey`/`many2many` tags) are **not** columns; they are listed as
FK/many2many notes and the implied join tables are documented in their domain
section.

---

## 2. Entity relationships (core tables)

```mermaid
erDiagram
    auth_user ||--|| judge_profile : "profile"
    judge_profile ||--o{ judge_submission : "submits"
    judge_problem ||--o{ judge_submission : "receives"
    judge_language ||--o{ judge_submission : "written in"
    judge_judge ||--o{ judge_submission : "graded on"
    judge_submission ||--|| judge_submissionsource : "source code"
    judge_submission ||--o{ judge_submissiontestcase : "per-case results"
    judge_submission ||--o| judge_contestsubmission : "scored as"
    judge_problem ||--o{ judge_contestproblem : "entered into"
    judge_contest ||--o{ judge_contestproblem : "lists problems"
    judge_contest ||--o{ judge_contestparticipation : "entries"
    judge_profile ||--o{ judge_contestparticipation : "joins"
    judge_contestparticipation ||--o{ judge_contestsubmission : "awards points"
    judge_contestparticipation ||--|| judge_rating : "rating change"
    judge_organization ||--o{ judge_class : "classes"
    judge_profile }o--o{ judge_organization : "member of"
    judge_profile ||--o{ judge_comment : "author"
    judge_comment ||--o{ judge_comment : "reply to"
    judge_blogpost ||--o{ judge_blogvote : "votes"
    judge_ticket ||--o{ judge_ticketmessage : "messages"
    judge_judge ||--o{ judge_runtimeversion : "runs"
    judge_language ||--o{ judge_runtimeversion : "version of"
```

---

## 3. Tables by domain

### 3.1 Auth & users

Django's `auth_*` tables are the shared login identity: v2 authenticates against
`auth_user` rows and never alters them.

#### `auth_user` — `models.AuthUser` · `claoj/models/profile.go`

Django's built-in user row; the login identity every `judge_profile` extends.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| username | VARCHAR(150) | N | UQ | |
| password | VARCHAR(128) | N | | hashed; empty string for OAuth-only accounts |
| first_name | VARCHAR(150) | N | | |
| last_name | VARCHAR(150) | N | | |
| email | VARCHAR(254) | N | | OAuth linking matches on this |
| is_staff | TINYINT(1) | N | | default 0 |
| is_active | TINYINT(1) | N | | default 1 |
| is_superuser | TINYINT(1) | N | | default 0 |
| date_joined | DATETIME(6) | N | | |
| last_login | DATETIME(6) | Y | | |

many2many: `auth_user_groups` → `auth_group` (join model `AuthUserGroup`).

#### `auth_group` — `models.AuthGroup` · `claoj/models/django_auth.go`

Django group; the "role" unit shared with the old Django admin.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(150) | N | UQ | |

many2many: `auth_group_permissions` → `auth_permission`.

#### `auth_permission` — `models.AuthPermission` · `claoj/models/django_auth.go`

Django permission; full codename is `"{app_label}.{codename}"`.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(255) | N | | |
| content_type_id | BIGINT UNSIGNED | N | FK -> `django_content_type.id` | |
| codename | VARCHAR(100) | N | | |

#### `django_content_type` — `models.DjangoContentType` · `claoj/models/django_auth.go`

Django content types; qualifies permission codenames with an app label.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| app_label | VARCHAR(100) | N | | |
| model | VARCHAR(100) | N | | |

Referenced by `judge_ticket.content_type_id`.

#### `auth_user_groups` — `models.AuthUserGroup` · `claoj/models/django_auth.go`

Django's user↔group join row.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | FK -> `auth_user.id` | |
| group_id | BIGINT UNSIGNED | N | FK -> `auth_group.id` | |

#### `auth_group_permissions` — `models.AuthGroupPermission` · `claoj/models/django_auth.go`

Django's group↔permission join row.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| group_id | BIGINT UNSIGNED | N | FK -> `auth_group.id` | |
| permission_id | BIGINT UNSIGNED | N | FK -> `auth_permission.id` | |

#### `auth_user_user_permissions` — `models.AuthUserPermission` · `claoj/models/django_auth.go`

Django's user↔direct-permission join row.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | FK -> `auth_user.id` | |
| permission_id | BIGINT UNSIGNED | N | FK -> `auth_permission.id` | |

#### `judge_profile` — `models.Profile` · `claoj/models/profile.go`

Per-user extended state; one row per `auth_user`, keyed by its own id everywhere else in v2.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | referenced as "user id" by all v2 feature tables |
| user_id | BIGINT UNSIGNED | N | UQ, FK -> `auth_user.id` | |
| about | LONGTEXT | Y | | |
| timezone | VARCHAR(50) | N | | |
| language_id | BIGINT UNSIGNED | N | FK -> `judge_language.id` | |
| points | DOUBLE | N | IDX | default 0; displayed rating |
| performance_points | DOUBLE | N | IDX | default 0 |
| contribution_points | INT | N | IDX | default 0; computed, see `claoj/contribution`. Written only by `contribution.Recalculate`: after votes, ticket decisions and saved problems, and for everything else (such as a contest that ended) at API start and every 12 hours. Never edit it by hand |
| problem_count | INT | N | IDX | default 0 |
| ace_theme | VARCHAR(30) | N | | default `'auto'` |
| site_theme | VARCHAR(10) | N | | default `'auto'` |
| last_access | DATETIME(6) | N | | |
| ip | VARCHAR(39) | Y | | last known IP (v6-safe width) |
| display_rank | VARCHAR(10) | N | | default `'user'` |
| mute | TINYINT(1) | N | | default 0 |
| is_unlisted | TINYINT(1) | N | | default 0 |
| is_banned_from_problem_voting | TINYINT(1) | N | | NOT NULL with no DB default in the v1 schema |
| ban_reason | LONGTEXT | Y | | |
| rating | INT | Y | | |
| user_script | LONGTEXT | N | | |
| current_contest_id | BIGINT UNSIGNED | Y | UQ | |
| math_engine | VARCHAR(4) | N | | |
| is_totp_enabled | TINYINT(1) | N | | default 0 |
| is_webauthn_enabled | TINYINT(1) | N | | default 0 |
| totp_key | VARCHAR(255) | Y | | stored encrypted |
| scratch_codes | VARCHAR(255) | Y | | stored encrypted |
| last_totp_timecode | INT | N | | default 0 |
| api_token | VARCHAR(64) | Y | | |
| notes | LONGTEXT | Y | | staff notes |
| data_last_downloaded | DATETIME(6) | Y | | |
| username_display_override | VARCHAR(100) | N | | default `''` |

FK: `judge_language` (`Language`), `auth_user` (`User`).
many2many: `judge_profile_organizations` → `judge_organization` (join model
`ProfileOrganization`).

#### `judge_webauthncredential` — `models.WebAuthnCredential` · `claoj/models/profile.go`

Registered passkey/WebAuthn credentials.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| name | VARCHAR(100) | N | | label chosen by the user |
| cred_id | VARCHAR(255) | N | UQ | credential id |
| public_key | LONGTEXT | N | | |
| counter | BIGINT | N | | signature counter |

#### `totp_device` — `models.TotpDevice` · `claoj/models/runtime.go`

v2-only TOTP secret per profile (supersedes `judge_profile.totp_key`).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ (`uq_totp_device_user_id`) | |
| secret | VARCHAR(255) | N | | stored encrypted |
| confirmed | TINYINT(1) | N | | default 0 |
| created_at | DATETIME(6) | N | | |

Provisioned by `scripts/v2_runtime_tables.sql`.

#### `backup_code` — `models.BackupCode` · `claoj/models/runtime.go`

v2-only 2FA backup codes.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX (`idx_backup_code_user_id`) | |
| code | VARCHAR(64) | N | | hashed |
| used | TINYINT(1) | N | | default 0 |
| created_at | DATETIME(6) | N | | |

#### `oauth_user_link` — `models.OAuthUserLink` · `claoj/api/v2/auth/oauth_helpers.go`

Links a Google/GitHub OAuth account to a local `auth_user`.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ `idx_oauth_link(user_id, provider)` | |
| provider | VARCHAR(20) | N | UQ `idx_oauth_link(user_id, provider)`, UQ `idx_oauth_provider_account(provider, provider_id)` | |
| provider_id | VARCHAR(100) | N | UQ `idx_oauth_provider_account(provider, provider_id)` | provider's user id; one local account per provider account |
| email | VARCHAR(254) | N | | |
| access_token | LONGTEXT | Y | | |
| refresh_token | LONGTEXT | Y | | |
| expiry | DATETIME(6) | Y | | |
| created_at | DATETIME(6) | N | | |

Declared outside `models/`; provisioned by `scripts/v2_runtime_tables.sql`.

#### `profile_avatar` — `models.ProfileAvatar` · `claoj/models/profile_avatar.go`

v2-only uploaded avatar (stored on R2) overriding the Gravatar identicon.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| profile_id | BIGINT UNSIGNED | N | PK (no autoincrement) | `judge_profile.id`; no row = identicon |
| url | VARCHAR(255) | N | | R2 URL |
| updated_at | DATETIME(6) | N | | |

### 3.2 Problems

Problem statements and their DMOJ-format data. `judge_problem` is the DMOJ
problem the judges read; test data lives in `judge_problemdata` +
`judge_problemtestcase`.

#### `judge_problem` — `models.Problem` · `claoj/models/problem.go`

The problem itself: limits, visibility, scoring defaults.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| code | VARCHAR(32) | N | UQ | DMOJ problem code, e.g. `knap` |
| name | VARCHAR(100) | N | IDX | |
| source | VARCHAR(200) | N | IDX | default `''` |
| description | LONGTEXT | N | | statement body |
| pdf_url | VARCHAR(200) | N | | default `''` |
| group_id | BIGINT UNSIGNED | N | FK -> `judge_problemgroup.id` | |
| time_limit | DOUBLE | N | | |
| memory_limit | BIGINT UNSIGNED | N | | |
| short_circuit | TINYINT(1) | N | | default 0 |
| points | DOUBLE | N | | |
| partial | TINYINT(1) | N | | default 0 |
| is_public | TINYINT(1) | N | IDX | default 0 |
| is_manually_managed | TINYINT(1) | N | IDX | default 0 |
| date | DATETIME(6) | Y | IDX | |
| license_id | BIGINT UNSIGNED | Y | FK -> `judge_license.id` | |
| og_image | VARCHAR(150) | N | | default `''` |
| summary | LONGTEXT | N | | |
| user_count | INT | N | | default 0 |
| ac_rate | DOUBLE | N | | default 0 |
| is_full_markup | TINYINT(1) | N | | default 0 |
| submission_source_visibility_mode | VARCHAR(1) | N | | `A`/`S`/`O`/`F`, default `'F'` |
| testcase_visibility_mode | VARCHAR(1) | N | | `A`/`C`/`O`, default `'C'` |
| is_organization_private | TINYINT(1) | N | | default 0 |
| suggester_id | BIGINT UNSIGNED | Y | FK -> `judge_profile.id` | real Django field, not the removed `suggestion_*` workflow |

FKs: `ProblemGroup`, `License`, `Suggester`.
many2many: `judge_problem_authors`, `judge_problem_curators`,
`judge_problem_testers`, `judge_problem_types`, `judge_problem_allowed_languages`,
`judge_problem_organizations`, `judge_problem_banned_users`,
`judge_judge_problems`.

#### `judge_problemgroup` — `models.ProblemGroup` · `claoj/models/problem.go`

Problem grouping (the `group_id` taxonomy).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(20) | N | UQ | |
| full_name | VARCHAR(100) | N | | |

#### `judge_problemtype` — `models.ProblemType` · `claoj/models/problem.go`

Problem tags/types, m2m to problems.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(20) | N | UQ | |
| full_name | VARCHAR(100) | N | | |

#### `judge_license` — `models.License` · `claoj/models/problem.go`

Available licenses for problems and editorials.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(20) | N | UQ | |
| link | VARCHAR(256) | N | | |
| name | VARCHAR(256) | N | | |
| display | VARCHAR(256) | N | | default `''` |
| icon | VARCHAR(256) | N | | default `''` |
| text | LONGTEXT | N | | |

#### `judge_problemtranslation` — `models.ProblemTranslation` · `claoj/models/problem.go`

Localised problem name/statement per language code.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | |
| language | VARCHAR(7) | N | | language code (`en`, `vi`) |
| name | VARCHAR(100) | N | IDX | |
| description | LONGTEXT | N | | |

#### `judge_problemclarification` — `models.ProblemClarification` · `claoj/models/problem.go`

A clarification attached to a problem statement (Django's own model).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | |
| description | LONGTEXT | N | | |
| date | DATETIME(6) | N | | |

Do not confuse with `judge_contestclarification` (v2-only, contest-scoped Q&A).

#### `judge_languagelimit` — `models.LanguageLimit` · `claoj/models/problem.go`

Per-problem, per-language time/memory overrides.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | |
| language_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_language.id` | |
| time_limit | DOUBLE | N | | |
| memory_limit | INT | N | | |

#### `judge_solution` — `models.Solution` · `claoj/models/problem.go`

Editorial for a problem (one row per problem).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | UQ, FK -> `judge_problem.id` | one editorial per problem |
| pdf_url | VARCHAR(200) | N | | default `''` |
| content | LONGTEXT | N | | |
| is_public | TINYINT(1) | N | IDX | default 0 |
| is_official | TINYINT(1) | N | | **v2-only column**, default 0 |
| publish_on | DATETIME(6) | Y | IDX | |
| valid_until | DATETIME(6) | Y | | **v2-only column** |
| summary | LONGTEXT | Y | | **v2-only column** |
| language | VARCHAR(7) | N | | **v2-only column**, default `'en'` |

many2many: `judge_solution_authors`. The four v2-only columns are added by
`scripts/v2_runtime_tables.sql` on this Django-owned table.

#### `judge_problemdata` — `models.ProblemData` · `claoj/models/problem_data.go`

The DMOJ data bundle config for a problem (one row per problem).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | UQ, FK -> `judge_problem.id` | |
| zipfile | VARCHAR(100) | N | | default `''` |
| generator | VARCHAR(100) | N | | default `''` |
| output_prefix | INT | Y | | |
| output_limit | INT | Y | | |
| feedback | LONGTEXT | N | | default `''` |
| checker | VARCHAR(10) | N | | default `'standard'` |
| grader | VARCHAR(30) | N | | default `'standard'` |
| checker_args | LONGTEXT | N | | default `''` |
| custom_checker | VARCHAR(100) | N | | default `''` |
| custom_grader | VARCHAR(100) | N | | default `''` |
| custom_header | VARCHAR(100) | N | | default `''` |
| grader_args | LONGTEXT | N | | default `''` |

#### `judge_problemtestcase` — `models.ProblemTestCase` · `claoj/models/problem_data.go`

One testcase inside a problem's dataset.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| dataset_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | v1 naming: "dataset" points at the problem |
| order | INT | N | | |
| type | VARCHAR(1) | N | | `A`/`C`/`O`, default `'C'` |
| input_file | VARCHAR(100) | N | | default `''` |
| output_file | VARCHAR(100) | N | | default `''` |
| generator_args | LONGTEXT | N | | default `''` |
| points | DOUBLE | Y | | INT in v1; the API widens it on start (`models.WidenTestPoints`) |
| is_pretest | TINYINT(1) | N | | default 0 |
| output_prefix | INT | Y | | |
| output_limit | INT | Y | | |
| checker | VARCHAR(10) | N | | default `''` |
| checker_args | LONGTEXT | N | | default `''` |
| batch_dependencies | LONGTEXT | N | | NOT NULL, no DB default in v1 — inserts fail on MariaDB without it |

#### Implied many2many join tables (Problems)

No join model exists for these; Django created them, v2 writes rows through GORM.

| Table | Columns | Links |
|---|---|---|
| `judge_problem_authors` | `problem_id`, `profile_id` | `judge_problem` ↔ `judge_profile` |
| `judge_problem_curators` | `problem_id`, `profile_id` | `judge_problem` ↔ `judge_profile` |
| `judge_problem_testers` | `problem_id`, `profile_id` | `judge_problem` ↔ `judge_profile` |
| `judge_problem_types` | `problem_id`, `problemtype_id` | `judge_problem` ↔ `judge_problemtype` |
| `judge_problem_allowed_languages` | `problem_id`, `language_id` | `judge_problem` ↔ `judge_language` |
| `judge_problem_organizations` | `problem_id`, `organization_id` | `judge_problem` ↔ `judge_organization` |
| `judge_problem_banned_users` | `problem_id`, `profile_id` | `judge_problem` ↔ `judge_profile` |

### 3.3 Contests

Contest run, entries, scoreboard, and per-contest problem placement.

#### `judge_contest` — `models.Contest` · `claoj/models/contest.go`

A contest: schedule, visibility, scoreboard and format settings.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(32) | N | UQ | URL key |
| name | VARCHAR(100) | N | IDX | |
| description | LONGTEXT | N | | |
| start_time | DATETIME(6) | N | IDX | |
| end_time | DATETIME(6) | N | IDX | |
| time_limit | BIGINT | Y | | microseconds (Django `DurationField`) |
| summary | LONGTEXT | N | | |
| is_visible | TINYINT(1) | N | | default 0 |
| is_rated | TINYINT(1) | N | | default 0 |
| scoreboard_visibility | VARCHAR(1) | N | | default `'V'` |
| scoreboard_cache_timeout | BIGINT UNSIGNED | N | | default 0 |
| use_clarifications | TINYINT(1) | N | | display toggle only, default 1 |
| push_announcements | TINYINT(1) | N | | default 0 |
| rating_floor | INT | Y | | |
| rating_ceiling | INT | Y | | |
| performance_ceiling_override | BIGINT UNSIGNED | N | | |
| rate_all | TINYINT(1) | N | | default 0 |
| tester_see_scoreboard | TINYINT(1) | N | | default 0; NOT NULL, no DB default in v1 |
| tester_see_submissions | TINYINT(1) | N | | default 0; NOT NULL, no DB default in v1 |
| is_private | TINYINT(1) | N | | default 0 |
| hide_problem_tags | TINYINT(1) | N | | default 0 |
| hide_problem_authors | TINYINT(1) | N | | default 0 |
| run_pretests_only | TINYINT(1) | N | | default 0 |
| show_short_display | TINYINT(1) | N | | default 0 |
| is_organization_private | TINYINT(1) | N | | default 0 |
| limit_join_organizations | TINYINT(1) | N | | default 0 |
| og_image | VARCHAR(150) | N | | default `''` |
| logo_override_image | VARCHAR(150) | N | | default `''` |
| user_count | INT | N | | default 0; live entries, refreshed by `RefreshContestUserCount` |
| virtual_count | INT | N | | default 0; live + virtual runs |
| access_code | VARCHAR(255) | N | | default `''` |
| format_name | VARCHAR(32) | N | | default `'default'` |
| format_config | LONGTEXT | Y | | JSON (`JSONField`) |
| problem_label_script | LONGTEXT | N | | |
| locked_after | DATETIME(6) | Y | | |
| points_precision | INT | N | | default 3 |

No `max_submissions` here (that column belongs to `judge_contestproblem`;
`judge_contest.max_submissions` was dropped by `scripts/cleanup_v2_tables.sql`).
FK relations: `ContestProblems`.
many2many: `judge_contest_authors`, `judge_contest_curators`,
`judge_contest_testers`, `judge_contestproblem`, `judge_contest_tags`,
`judge_contest_organizations`, `judge_contest_banned_users`,
`judge_contest_private_contestants`,
`judge_contest_view_contest_scoreboard`, `judge_contest_join_organizations`,
`judge_contest_classes`.

#### `judge_contesttag` — `models.ContestTag` · `claoj/models/contest.go`

Contest tag with a display colour.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(20) | N | UQ | |
| color | VARCHAR(7) | N | | hex colour |
| description | LONGTEXT | N | | |

#### `judge_contestannouncement` — `models.ContestAnnouncement` · `claoj/models/contest.go`

Announcement posted inside a contest.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contest.id` | |
| title | VARCHAR(100) | N | | |
| description | LONGTEXT | N | | |
| date | DATETIME(6) | N | | |

#### `judge_contestclarification` — `models.ContestClarification` · `claoj/models/contest.go`

Contest-scoped Q&A thread (**v2-only table**, `judge_` prefix caveat).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contest.id` | |
| question | LONGTEXT | N | | |
| answer | LONGTEXT | Y | | |
| time | DATETIME(6) | N | | Go field `CreateTime` |
| is_answered | TINYINT(1) | N | | default 0 |
| is_inlined | TINYINT(1) | N | | default 0 |
| author_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |

#### `judge_contestparticipation` — `models.ContestParticipation` · `claoj/models/contest.go`

One user's entry (run) in a contest; scoreboard row source.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contest.id` | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| start | DATETIME(6) | N | | Go field `RealStart`, `db_column='start'` |
| score | DOUBLE | N | IDX | default 0 |
| cumtime | BIGINT UNSIGNED | N | | default 0 |
| is_disqualified | TINYINT(1) | N | | default 0 |
| tiebreaker | DOUBLE | N | | default 0 |
| virtual | INT | N | | `0` = live, `-1` = spectate, `> 0` = virtual run id |
| format_data | LONGTEXT | Y | | JSON (`JSONField`) |

#### `judge_contestproblem` — `models.ContestProblem` · `claoj/models/contest.go`

A problem entered into a contest, with its contest-specific scoring.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | |
| contest_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contest.id` | |
| points | INT | N | | |
| partial | TINYINT(1) | N | | default 1 |
| is_pretested | TINYINT(1) | N | | default 0 |
| order | BIGINT UNSIGNED | N | IDX | |
| output_prefix_override | INT | Y | | default 0 |
| max_submissions | INT | Y | | real Django field on `ContestProblem` |

#### `judge_contestsubmission` — `models.ContestSubmission` · `claoj/models/contest.go`

The contest-scoped score row for a submission.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| submission_id | BIGINT UNSIGNED | N | UQ, FK -> `judge_submission.id` | |
| problem_id | BIGINT UNSIGNED | N | IDX | FK-typed as `ContestProblem`; the column references the problem |
| participation_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contestparticipation.id` | |
| points | DOUBLE | N | | default 0 |
| is_pretest | TINYINT(1) | N | | default 0 |

#### `judge_rating` — `models.Rating` · `claoj/models/contest.go`

One rating change applied to a profile at the end of a rated contest.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| contest_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_contest.id` | |
| participation_id | BIGINT UNSIGNED | N | UQ, FK -> `judge_contestparticipation.id` | |
| rank | INT | N | | |
| rating | INT | N | | Go field `RatingVal` |
| mean | DOUBLE | N | | |
| performance | DOUBLE | N | | |
| last_rated | DATETIME(6) | N | IDX | |

#### `judge_contestmoss` — `models.ContestMoss` · `claoj/models/contest.go`

v1's MOSS report pointer per contest problem × language (Django's model; v2's
plagiarism feature uses `plagiarism_result` instead).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX | |
| problem_id | BIGINT UNSIGNED | N | IDX | |
| language | VARCHAR(10) | N | | |
| submission_count | BIGINT UNSIGNED | N | | default 0 |
| url | VARCHAR(200) | Y | | |

#### Implied many2many join tables (Contests)

| Table | Columns | Links |
|---|---|---|
| `judge_contest_authors` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_curators` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_testers` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_tags` | `contest_id`, `contesttag_id` | `judge_contest` ↔ `judge_contesttag` |
| `judge_contest_organizations` | `contest_id`, `organization_id` | `judge_contest` ↔ `judge_organization` |
| `judge_contest_join_organizations` | `contest_id`, `organization_id` | `judge_contest` ↔ `judge_organization` |
| `judge_contest_banned_users` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_private_contestants` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_view_contest_scoreboard` | `contest_id`, `profile_id` | `judge_contest` ↔ `judge_profile` |
| `judge_contest_classes` | `contest_id`, `class_id` | `judge_contest` ↔ `judge_class` |

### 3.4 Submissions & judging

The judge pipeline: submission row, its source, per-case results, and the judge
/language/runtime metadata.

#### `judge_submission` — `models.Submission` · `claoj/models/submission.go`

One submission and its judging verdict.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| problem_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_problem.id` | |
| date | DATETIME(6) | N | IDX | |
| time | DOUBLE | Y | IDX | seconds |
| memory | DOUBLE | Y | | KiB |
| points | DOUBLE | Y | IDX | |
| language_id | BIGINT UNSIGNED | N | FK -> `judge_language.id` | |
| status | VARCHAR(2) | N | IDX | `QU`/`P`/`G`/`D`/`IE`/`CE`/`AB`, default `'QU'` |
| result | VARCHAR(3) | Y | IDX | `AC`/`WA`/`TLE`/`MLE`/`OLE`/`IR`/`RTE`/`CE`/`IE`/`SC`/`AB` |
| error | LONGTEXT | Y | | |
| current_testcase | INT | N | | default 0 |
| batch | TINYINT(1) | N | | default 0 |
| case_points | DOUBLE | N | | default 0 |
| case_total | DOUBLE | N | | default 0 |
| judged_on_id | BIGINT UNSIGNED | Y | FK -> `judge_judge.id` | |
| judged_date | DATETIME(6) | Y | | |
| rejudged_date | DATETIME(6) | Y | | |
| is_pretested | TINYINT(1) | N | | default 0 |
| contest_object_id | BIGINT UNSIGNED | Y | IDX | generic contest FK (content-type style) |
| locked_after | DATETIME(6) | Y | | real Django field |
| is_archived | TINYINT(1) | N | | default 0 |

FKs: `Profile`, `Problem`, `Language`, `Judge`, `SubmissionSource`,
`SubmissionTestCase`.

Query plan note: the unscoped `/submissions` feed (no user, problem, contest
or organization filter, not best mode, no language filter) is sent with
`SELECT STRAIGHT_JOIN`. That makes MariaDB read `judge_submission`
newest-first through the `date` index and stop once the page is full.
Without it the optimizer starts from the visible problems, joins every one of
their submissions and sorts them all. On a copy with about 190k submissions,
page 1 went from 360–500 ms to 1 ms, and a page at offset 20,000 from about
385 ms to 60–85 ms, with the same rows. A language filter keeps the default
plan: forced, a rarely used language took about 330 ms instead of 1 ms.
SQLite (tests) skips the hint. See `SubmissionList` in
`claoj/api/v2/submission.go`.

#### `judge_submissionsource` — `models.SubmissionSource` · `claoj/models/submission.go`

The submitted source code (1:1 with the submission).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| submission_id | BIGINT UNSIGNED | N | UQ, FK -> `judge_submission.id` | |
| source | LONGTEXT | N | | |

#### `judge_submissiontestcase` — `models.SubmissionTestCase` · `claoj/models/submission.go`

Per-testcase judging output for one submission.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| submission_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_submission.id` | |
| case | INT | N | | case number |
| status | VARCHAR(3) | N | | |
| time | DOUBLE | Y | | |
| memory | DOUBLE | Y | | |
| points | DOUBLE | Y | | |
| total | DOUBLE | Y | | |
| batch | INT | Y | | batch group id |
| feedback | VARCHAR(50) | N | | default `''` |
| extended_feedback | LONGTEXT | N | | |
| output | LONGTEXT | N | | |

#### `judge_language` — `models.Language` · `claoj/models/runtime.go`

A language the judges can compile/run, including its source template.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(10) | N | UQ | e.g. `cpp`, `py3` |
| name | VARCHAR(20) | N | | |
| short_name | VARCHAR(10) | Y | | |
| common_name | VARCHAR(20) | N | | |
| ace | VARCHAR(20) | N | | editor mode |
| pygments | VARCHAR(20) | N | | highlighter lexer |
| template | LONGTEXT | N | | DMOJ submission template |
| info | VARCHAR(50) | N | | default `''` |
| description | LONGTEXT | N | | |
| extension | VARCHAR(10) | N | | source file extension |
| file_only | TINYINT(1) | N | | default 0 |
| file_size_limit | INT | N | | default 0 |
| include_in_problem | TINYINT(1) | N | | default 0 |

#### `judge_judge` — `models.Judge` · `claoj/models/runtime.go`

A registered judge agent (one row per `claoj_v2_judge*` container).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(50) | N | UQ | e.g. `Vịt Toàn Năng` |
| created | DATETIME(6) | N | | |
| auth_key | VARCHAR(100) | N | | agent auth token |
| is_blocked | TINYINT(1) | N | | default 0 |
| is_disabled | TINYINT(1) | N | | default 0 |
| tier | INT | N | | v1 tier; informational in v2, no tier routing |
| online | TINYINT(1) | N | | default 0 |
| start_time | DATETIME(6) | Y | | |
| ping | DOUBLE | Y | | |
| load | DOUBLE | Y | | |
| description | LONGTEXT | N | | |
| last_ip | VARCHAR(39) | Y | | |

many2many: `judge_judge_problems`, `judge_judge_runtimes`.
Routing is decided by `judge_role` / `contest_judge` (v2-owned), not by `tier`.

#### `judge_runtimeversion` — `models.RuntimeVersion` · `claoj/models/runtime.go`

A language version installed on a judge.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| language_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_language.id` | |
| judge_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_judge.id` | |
| name | VARCHAR(64) | N | | |
| version | VARCHAR(64) | N | | default `''` |
| priority | INT | N | | default 0 |

#### `judge_judge_problems` (join, no model)

`judge_id`, `problem_id` — `judge_judge` ↔ `judge_problem`.

#### `judge_judge_runtimes` (join, no model)

`judge_id`, `language_id` — `judge_judge` ↔ `judge_language`.

### 3.5 Organizations

School/team groupings, classes, membership and join requests.

#### `judge_organization` — `models.Organization` · `claoj/models/profile.go`

An organisation (school/team) with membership and ranking stats.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| name | VARCHAR(128) | N | | |
| slug | VARCHAR(128) | N | | |
| short_name | VARCHAR(20) | N | | |
| about | LONGTEXT | N | | |
| creation_date | DATETIME(6) | N | | |
| is_open | TINYINT(1) | N | | default 0; open to join requests |
| is_unlisted | TINYINT(1) | N | | default 1 |
| slots | INT | Y | | member cap |
| access_code | VARCHAR(7) | Y | | code to self-join |
| logo_override_image | VARCHAR(150) | N | | default `''` |
| member_count | INT | N | | default 0 |
| performance_points | DOUBLE | N | | default 0 |
| class_required | TINYINT(1) | N | | NOT NULL, no DB default in v1; org creation failed without it |

FK: `Admins`/`Members`.
many2many: `judge_organization_admins`, `judge_profile_organizations`.

#### `judge_class` — `models.Class` · `claoj/models/profile.go`

An organisation-scoped student class.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| organization_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_organization.id` | |
| name | VARCHAR(128) | N | UQ | |
| slug | VARCHAR(128) | N | | |
| description | LONGTEXT | N | | |
| is_active | TINYINT(1) | N | | default 1 |
| access_code | VARCHAR(7) | Y | | |

many2many: `judge_class_admins`, `judge_class_members`.

#### `judge_organizationrequest` — `models.OrganizationRequest` · `claoj/models/profile.go`

A user's pending/approved/rejected request to join an organisation.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| organization_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_organization.id` | |
| time | DATETIME(6) | N | | |
| state | VARCHAR(1) | N | | `P` pending, `A` approved, `R` rejected |
| reason | LONGTEXT | N | | |

#### `judge_profile_organizations` — `models.ProfileOrganization` · `claoj/models/org_member.go`

v1's sorted-m2m membership table; `sort_value` orders a profile's organisations.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| profile_id | BIGINT UNSIGNED | N | FK -> `judge_profile.id` | no `id` column in the model |
| organization_id | BIGINT UNSIGNED | N | FK -> `judge_organization.id` | |
| sort_value | INT | N | | NOT NULL, no default — must be written by `models.AddOrganizationMember` (gorm's association append fails on MariaDB) |

#### `judge_organization_admins` (join, no model)

`organization_id`, `profile_id` — `judge_organization` ↔ `judge_profile`.

#### `judge_class_admins` (join, no model)

`class_id`, `profile_id` — `judge_class` ↔ `judge_profile`.

#### `judge_class_members` (join, no model)

`class_id`, `profile_id` — `judge_class` ↔ `judge_profile`.

### 3.6 Comments, blog & tickets

#### `judge_comment` — `models.Comment` · `claoj/models/comment.go`

A comment thread node (django-mptt tree) attached to a page key.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| author_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| time | DATETIME(6) | N | | |
| page | VARCHAR(30) | N | IDX | `p:<code>`, `s:<code>`, `c:<key>`, `b:<blog id>`, `l:<lesson id>` |
| score | INT | N | IDX | default 0 |
| body | LONGTEXT | N | | |
| hidden | TINYINT(1) | N | | default 0 |
| parent_id | BIGINT UNSIGNED | Y | IDX, self-FK -> `judge_comment.id` | |
| revisions | INT | N | | v1 edit counter, default 1; v2 history is a separate table |
| lft | INT | N | IDX | MPTT (django-mptt managed) |
| rght | INT | N | IDX | MPTT |
| tree_id | INT | N | IDX | MPTT |
| level | INT | N | IDX | MPTT |

#### `judge_commentvote` — `models.CommentVote` · `claoj/models/comment.go`

One user's vote on a comment.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| comment_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_comment.id` | |
| voter_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| score | INT | N | | +1/-1 |

#### `judge_commentlock` — `models.CommentLock` · `claoj/models/comment.go`

A page whose comment box is closed.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| page | VARCHAR(30) | N | UQ | same key format as `judge_comment.page` |

#### `judge_commentrevision` — `models.CommentRevision` · `claoj/models/comment.go` (duplicate declaration in `claoj/api/v2/comment.go`)

Comment edit history (**v2-only table** on a `judge_`-prefixed name).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| comment_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_comment.id` | |
| editor_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| time | DATETIME(6) | N | | |
| body | LONGTEXT | N | | body at revision time |
| reason | VARCHAR(200) | Y | | |

#### `judge_blogpost` — `models.BlogPost` · `claoj/models/interface.go`

A blog post; authorship is only the m2m (there is no `author_id` column).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| title | VARCHAR(100) | N | | |
| slug | VARCHAR(100) | N | | |
| publish_on | DATETIME(6) | N | | |
| content | LONGTEXT | N | | |
| summary | LONGTEXT | N | | |
| visible | TINYINT(1) | N | | default 0 |
| sticky | TINYINT(1) | N | | default 0 |
| score | INT | N | | default 0 |
| global_post | TINYINT(1) | N | | default 0; shown outside its org |
| og_image | VARCHAR(150) | N | | default `''` |
| organization_id | BIGINT UNSIGNED | Y | IDX, FK -> `judge_organization.id` | |

many2many: `judge_blogpost_authors`.

#### `judge_blogvote` — `models.BlogVote` · `claoj/models/interface.go`

One user's vote on a blog post.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| blog_id | BIGINT UNSIGNED | N | UQ `idx_blog_voter(blog_id, voter_id)`, FK -> `judge_blogpost.id` | |
| voter_id | BIGINT UNSIGNED | N | UQ `idx_blog_voter(blog_id, voter_id)`, FK -> `judge_profile.id` | |
| score | INT | N | | |

#### `judge_ticket` — `models.Ticket` · `claoj/models/ticket.go`

A support ticket, optionally linked to a problem/contest/blog object.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| title | VARCHAR(100) | N | | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | belongs-to forced (`references:ID`) because `judge_profile` also has a `user_id` column |
| time | DATETIME(6) | N | | |
| notes | LONGTEXT | N | | default `''` |
| content_type_id | BIGINT UNSIGNED | N | IDX, → `django_content_type.id` | `0` = no linked object (v2 dropped the Django FK) |
| object_id | BIGINT UNSIGNED | N | | id of the linked object |
| is_contributive | TINYINT(1) | N | | default 0 |
| is_open | TINYINT(1) | N | | default 1 |

many2many: `judge_ticket_assignees`. `user_restriction.appeal_ticket_id` may
point here.

#### `judge_ticketmessage` — `models.TicketMessage` · `claoj/models/ticket.go`

One message in a ticket thread.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| ticket_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_ticket.id` | |
| user_id | BIGINT UNSIGNED | N | IDX, FK -> `judge_profile.id` | |
| body | LONGTEXT | N | | |
| time | DATETIME(6) | N | | |

#### `judge_generalissue` — `models.GeneralIssue` · `claoj/models/ticket.go`

Django's "general issue" link rows (external issue tracker URL).

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| issue_url | VARCHAR(200) | N | | |

#### `judge_blogpost_authors` (join, no model)

`blogpost_id`, `profile_id` — `judge_blogpost` ↔ `judge_profile`.

#### `judge_ticket_assignees` (join, no model)

`ticket_id`, `profile_id` — `judge_ticket` ↔ `judge_profile`.

### 3.7 Site config & CMS

#### `judge_miscconfig` — `models.MiscConfig` · `claoj/models/interface.go`

Key/value site configuration store. `contribution_values` holds the contribution point values as
JSON; change them under Admin > Contribution points, which also recalculates every total.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(30) | N | IDX | not unique (v1 `db_index`) |
| value | LONGTEXT | N | | |

#### `judge_navigationbar` — `models.NavigationBar` · `claoj/models/interface.go`

Header/nav entries (MPTT tree) with an activation regex.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(10) | N | | |
| label | VARCHAR(20) | N | | |
| path | VARCHAR(255) | N | | |
| regex | LONGTEXT | N | | route pattern that activates the entry |
| parent_id | BIGINT UNSIGNED | Y | IDX, self-FK -> `judge_navigationbar.id` | |
| order | INT | N | | default 0 |
| lft | INT | N | IDX | MPTT |
| rght | INT | N | IDX | MPTT |
| tree_id | INT | N | IDX | MPTT |
| level | INT | N | IDX | MPTT |

#### `django_flatpage` — `models.FlatPage` · `claoj/models/cms.go`

Django flatpage (static CMS page). Django 4.2: no `site` column, sites are the m2m below.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| url | VARCHAR(100) | N | IDX | unique per site, not globally |
| title | VARCHAR(200) | N | | |
| content | LONGTEXT | N | | |
| enable_comments | TINYINT(1) | N | | default 0 |
| template_name | VARCHAR(70) | N | | |
| registration_required | TINYINT(1) | N | | default 0 |

#### `django_flatpage_sites` — `models.FlatPageSite` · `claoj/models/cms.go`

Django's flatpage↔site join row.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| flatpage_id | BIGINT UNSIGNED | N | UQ `uq_flatpage_site(flatpage_id, site_id)`, FK -> `django_flatpage.id` | |
| site_id | BIGINT UNSIGNED | N | UQ `uq_flatpage_site(flatpage_id, site_id)` | always 1 (`models.CMSSiteID`) |

#### `django_redirect` — `models.Redirect` · `claoj/models/cms.go`

Django redirect: old path → new path per site.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| site_id | BIGINT UNSIGNED | N | UQ `uq_redirect_site_old(site_id, old_path)` | always 1 |
| old_path | VARCHAR(200) | N | UQ `uq_redirect_site_old(site_id, old_path)` | |
| new_path | VARCHAR(200) | N | | |

### 3.8 v2-owned

Tables v2 creates and owns; the ones in `models.V2OwnedModels` are AutoMigrated
on API start, the rest come from `scripts/v2_runtime_tables.sql`. `user_id`
columns here are `judge_profile.id`, never `auth_user.id`.

#### `rating_decay` — `models.RatingDecay` · `claoj/models/rating_decay.go`

Inactivity penalty: rating points removed for skipping a contest. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ `idx_rating_decay_user_contest` | |
| contest_id | BIGINT UNSIGNED | N | IDX, UQ `idx_rating_decay_user_contest` | |
| amount | INT | N | | |
| created_at | DATETIME(6) | N | | |

#### `user_streak` — `models.UserStreak` · `claoj/models/user_streak.go`

Cached daily-solving streak per profile. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| user_id | BIGINT UNSIGNED | N | PK (no autoincrement) | |
| current | INT | N | IDX | default 0 |
| longest | INT | N | | default 0 |
| freezes | INT | N | | default 0 |
| state | VARCHAR(8) | N | | default `'normal'` |
| grace_until | DATE | Y | | |
| last_solve_day | DATE | Y | | |
| reminded_on | DATE | Y | | |
| frozen_days | TEXT | N | | |
| updated_at | DATETIME(6) | N | | |

#### `streak_freeze_grant` — `models.StreakFreezeGrant` · `claoj/models/user_streak.go`

Streak freeze giveaways (e.g. after an outage): every user whose streak history covers `day` gets `quantity` extra freezes at the start of that day, above the earned cap of 2. `user_id` NULL grants to every user; otherwise only that profile (a `judge_profile.id`, never an `auth_user.id`) gets it. Insert a row by SQL or the admin page; the streak replay reads them on every refresh. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| day | DATE | N | IDX | calendar day, in each user's timezone |
| quantity | BIGINT | N | | |
| reason | VARCHAR(255) | N | | |
| user_id | BIGINT UNSIGNED | Y | IDX | `NULL` = every user; else that profile |
| created_at | DATETIME(6) | N | | |

#### `contest_registration` — `models.ContestRegistration` · `claoj/models/contest_registration.go`

Sign-up for an upcoming contest; approved automatically when it starts. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX, UQ `idx_contest_registration(contest_id, profile_id)` | |
| profile_id | BIGINT UNSIGNED | N | UQ `idx_contest_registration(contest_id, profile_id)` | |
| created_at | DATETIME(6) | N | | |
| notified_at | DATETIME(6) | Y | | set by `jobs.NotifyContestStarts` |
| participation_id | BIGINT UNSIGNED | Y | IDX | live entry created for the user, if any |

#### `user_restriction` — `models.UserRestriction` · `claoj/models/restriction.go`

One restriction (ban/mute/etc.) on a profile; rows are never deleted. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX `idx_user_restriction_user_kind(user_id, kind, ends_at)` | |
| kind | VARCHAR(16) | N | IDX (composite above) | |
| reason | TEXT | N | | |
| starts_at | DATETIME(6) | N | | |
| ends_at | DATETIME(6) | Y | IDX (composite above) | `NULL` = permanent |
| issued_by | BIGINT UNSIGNED | Y | | profile id |
| lifted_at | DATETIME(6) | Y | | |
| lifted_by | BIGINT UNSIGNED | Y | | profile id |
| source | VARCHAR(32) | N | | default `'manual'` |
| appeal_ticket_id | BIGINT UNSIGNED | Y | → `judge_ticket.id` | |
| created_at | DATETIME(6) | N | | |

#### `user_restriction_baseline` — `models.UserRestrictionBaseline` · `claoj/models/restriction.go`

Pre-restriction `judge_profile`/`auth_user` values, so lifting restores them. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| user_id | BIGINT UNSIGNED | N | PK (no autoincrement) | |
| fields | TEXT | N | | JSON object: field → previous value |

#### `burst_flag` — `models.BurstFlag` · `claoj/models/burst_flag.go`

A practice-solve burst flagged for admin review. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX `idx_burst_flag_user_status(user_id, status)` | |
| status | VARCHAR(16) | N | IDX `idx_burst_flag_status_score(status, score)`, composite above | |
| window_start | DATETIME(6) | N | | |
| window_end | DATETIME(6) | N | | |
| submission_ids | TEXT | N | | JSON `[]uint` |
| signals | TEXT | N | | JSON; admin-only |
| score | DOUBLE | N | IDX (composite above) | default 0 |
| decided_by | BIGINT UNSIGNED | Y | | |
| decided_at | DATETIME(6) | Y | | |
| decision_note | TEXT | N | | |
| reference_status | VARCHAR(16) | N | | default `'none'` |
| reference_report | LONGTEXT | Y | | |
| created_at | DATETIME(6) | N | | |
| updated_at | DATETIME(6) | N | | |

#### `judge_role` — `models.JudgeRole` · `claoj/models/judge_routing.go`

Per-judge routing flags; a judge with no row serves the normal queue only. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| judge_id | BIGINT UNSIGNED | N | PK (no autoincrement) | `judge_judge.id` |
| normal | TINYINT(1) | N | | grades the shared queue; no `default` tag on purpose |
| new_contests | TINYINT(1) | N | | every new contest gets this judge |

Name collides with the old v2 migration table dropped by
`scripts/cleanup_v2_tables.sql` — see gotchas.

#### `contest_judge` — `models.ContestJudge` · `claoj/models/judge_routing.go`

Dedicates judges to a contest; while it runs only these judges grade it. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| contest_id | BIGINT UNSIGNED | N | PK (composite) | |
| judge_id | BIGINT UNSIGNED | N | PK (composite), IDX | |

#### `achievement` — `models.Achievement` · `claoj/models/achievement.go`

A badge definition (builtin rows seeded by key, custom rows `custom:{id}`). AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| key | VARCHAR(64) | N | UQ | |
| builtin | TINYINT(1) | N | | default 0 |
| kind | VARCHAR(16) | N | | `builtin`/`manual`/`template`, default `'builtin'` |
| template | VARCHAR(32) | N | | default `''` |
| params | TEXT | N | | |
| name_vi | VARCHAR(150) | N | | default `''` |
| name_en | VARCHAR(150) | N | | default `''` |
| desc_vi | TEXT | N | | |
| desc_en | TEXT | N | | |
| icon | VARCHAR(32) | N | | default `''` |
| colour | VARCHAR(16) | N | | default `''` |
| hidden | TINYINT(1) | N | | default 0 |
| active | TINYINT(1) | N | | default 1 |
| levels | TEXT | N | | JSON array of thresholds |
| holders | TEXT | N | | |
| created_at | DATETIME(6) | N | | |

#### `user_achievement` — `models.UserAchievement` · `claoj/models/achievement.go`

A profile's unlocked badge and level. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ `idx_user_achievement(user_id, achievement_id)` | profile id |
| achievement_id | BIGINT UNSIGNED | N | IDX, UQ `idx_user_achievement(user_id, achievement_id)`, FK -> `achievement.id` | |
| level | INT | N | | default 1; only rises for builtin/template |
| unlocked_at | DATETIME(6) | N | | |
| level_at | DATETIME(6) | N | | |
| awarded_by | BIGINT UNSIGNED | Y | | profile id; manual awards can be revoked |
| seen_at | DATETIME(6) | Y | | `NULL` while the unlock/level is new to the owner |

#### `profile_featured_achievement` — `models.FeaturedAchievement` · `claoj/models/achievement.go`

Pins up to three badges to a profile's top. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ `idx_featured_position(user_id, position)` | profile id |
| achievement_id | BIGINT UNSIGNED | N | IDX, FK -> `achievement.id` | |
| position | INT | N | UQ `idx_featured_position(user_id, position)` | 0–2 |

#### `notification` — `models.Notification` · `claoj/models/notification.go`

In-app notification. Provisioned by `scripts/v2_runtime_tables.sql`, **not** AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX (`idx_notification_user_id`) | |
| type | VARCHAR(20) | N | | `submission`, `contest`, `ticket`, … |
| title | VARCHAR(200) | N | | `@<i18n key>` for templated notifications |
| message | LONGTEXT | N | | JSON values when templated |
| link | VARCHAR(500) | Y | | |
| read | TINYINT(1) | N | | default 0; reserved word, quoted in SQL |
| created_at | DATETIME(6) | N | IDX (`idx_notification_created_at`) | |

#### `notification_preference` — `models.NotificationPreference` · `claoj/models/notification.go`

Per-user notification toggles. In `V2OwnedModels` (AutoMigrated) — the one
Django-era-named exception the spec made.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | UQ (`uq_notification_preference_user_id`) | |
| web_on_submission_result | TINYINT(1) | N | | default 1 |
| web_on_contest_start | TINYINT(1) | N | | default 1 |
| web_on_ticket_reply | TINYINT(1) | N | | default 1 |
| web_on_streak_reminder | TINYINT(1) | N | | default 1; **not in `scripts/v2_runtime_tables.sql`** — created only via AutoMigrate |
| web_on_rating, web_on_rated_contest, web_on_official_post, web_on_comment_reply, web_on_contest_reminder, web_on_organization_contest, web_on_post_comment, web_on_contest_score, web_on_invitation_reminder, web_on_site_update | TINYINT(1) | N | | default 1; AutoMigrate only |
| web_on_organization_post | TINYINT(1) | N | | default 0; AutoMigrate only |

#### `notification_subject` — `models.NotificationSubject` · `claoj/models/notification_kind.go`

What a notification is about, so that lists and counts leave out what the reader may no longer open.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| notification_id | BIGINT UNSIGNED | N | PK -> `notification.id` | |
| user_id | BIGINT UNSIGNED | N | IDX (`idx_notification_subject_user`: user_id, kind, subject_id) | auth_user id |
| kind | VARCHAR(20) | N | IDX (`idx_notification_subject`: kind, subject_id) | `contest`, `post`, `update`, `comment`, `post_comments`, `invitation`, `cancelled` |
| subject_id | BIGINT UNSIGNED | N | see kind | |
| first_id, last_id | BIGINT UNSIGNED | N | -> `judge_comment.id` | the comments that a merged notification counts; 0 for other kinds |

#### `notification_event` — `models.NotificationEvent` · `claoj/models/notification_kind.go`

One row for each thing that many people are told once. The row `baseline` says that
the first sweep, which tells nothing, is over: **deleting the rows announces everything again**.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| kind, subject_id, version | VARCHAR(24), BIGINT UNSIGNED, VARCHAR(20) | N | PK | version: start time of a reminder, otherwise empty |
| reached | BIGINT UNSIGNED | N | -> `judge_profile.id` | the last person told |
| created_at | DATETIME(3) | N | | |
| done_at | DATETIME(3) | Y | IDX | |
| cleared_at | DATETIME(3) | Y | | when the notifications of an old announcement were deleted |

#### `contest_notice` — `models.ContestNotice` · `claoj/models/notification_kind.go`

What the people registered for a contest were told last: `contest_id` (PK), `name`, `start_time`,
`end_time`, `time_limit` (microseconds, 0 for none), `cancelled`.

#### `contest_score_change` — `models.ContestScoreChange` · `claoj/models/notification_kind.go`

The score of a finished participation before it was judged again, until its owner was told:
`participation_id` (PK), `old_score`, `changed_at`.

#### `site_update` — `models.SiteUpdate` · `claoj/models/notification_kind.go`

"What's new" entries: `id`, `title_vi`, `title_en`, `text_vi`, `text_en` (Markdown), `author_id`
(profile id), `published_at` (NULL for a draft), `created_at`, `updated_at`.

#### `plagiarism_result` — `models.PlagiarismResult` · `claoj/models/plagiarism.go`

compare50 plagiarism report pointer per contest problem × language.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| contest_id | BIGINT UNSIGNED | N | IDX (`idx_plagiarism_result_contest_id`) | |
| problem_id | BIGINT UNSIGNED | N | | |
| language | VARCHAR(20) | N | | |
| submission_count | BIGINT UNSIGNED | N | | default 0 |
| report_path | VARCHAR(255) | Y | | relative to the contest report dir, e.g. `knap/cpp` |
| created_at | DATETIME(6) | N | | |

#### `plagiarism_ai_reference` — `models.PlagiarismAIReference` · `claoj/models/plagiarism.go`

AI-written or admin-supplied reference solution per problem × language.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX `idx_plagiarism_ai_reference_problem(problem_id, language)` | |
| language | VARCHAR(20) | N | IDX (composite above) | |
| source | LONGTEXT | N | | |
| origin | VARCHAR(10) | N | | `'generated'` or `'admin'` |
| model | VARCHAR(100) | Y | | generating model name |
| created_by | BIGINT UNSIGNED | Y | | `judge_profile.id` |
| created_at | DATETIME(6) | N | | |

#### `lesson_course` — `models.LessonCourse` · `claoj/models/lesson.go`

A course: its own stages, lessons, tracks and enrolments. `lesson.SeedCourses` creates
row 1 when the table is empty; what existed before courses belongs to it. AutoMigrated.

Before rolling back to a release without courses, unpublish the lessons and tracks of
hidden courses: that release shows every published one. It also reads the old
`lesson_enrollment`, which has no one who joined since. Course 1 cannot be deleted.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| slug | VARCHAR(100) | N | UQ | |
| title | VARCHAR(150) | N | | |
| summary | VARCHAR(300) | N | | default `''` |
| position | INT | N | | default 0 |
| is_public | TINYINT(1) | N | | default 0; hides its lessons and tracks too |

#### `lesson_stage` — `models.LessonStage` · `claoj/models/lesson.go`

One step of a course. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| course_id | BIGINT UNSIGNED | N | IDX, → `lesson_course.id` | default 1; never changes |
| title | VARCHAR(100) | N | | |
| summary | TEXT | N | | |
| position | INT | N | | default 0 |

#### `lesson` — `models.Lesson` · `claoj/models/lesson.go`

One lesson of a stage; `judge.edit_lesson` writes, `judge.publish_lesson` publishes (seeded by `lesson.SeedPermissions`). AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| stage_id | BIGINT UNSIGNED | N | IDX, → `lesson_stage.id` | |
| slug | VARCHAR(100) | N | UQ | |
| title | VARCHAR(150) | N | | |
| summary | VARCHAR(300) | N | | default `''` |
| content | LONGTEXT | N | | |
| position | INT | N | | default 0 |
| author_id | BIGINT UNSIGNED | Y | → `judge_profile.id` | |
| is_public | TINYINT(1) | N | | default 0 |
| published_at | DATETIME(3) | Y | | first publish; never cleared |
| version | INT | N | | default 1; +1 per content save or stage change |
| created_at | DATETIME(3) | N | | |
| updated_at | DATETIME(3) | N | | |

#### `lesson_problem` — `models.LessonProblem` · `claoj/models/lesson.go`

Practice problems of a lesson; removed with the problem. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| lesson_id | BIGINT UNSIGNED | N | UQ `idx_lesson_problem(lesson_id, problem_id)`, → `lesson.id` | |
| problem_id | BIGINT UNSIGNED | N | IDX, UQ (composite above), → `judge_problem.id` | |
| position | INT | N | | default 0 |
| is_required | TINYINT(1) | N | | |

#### `lesson_course_enrollment` — `models.LessonCourseEnrollment` · `claoj/models/lesson.go`

Readers who joined a course; only they see progress and the home page card.
Progress itself comes from submissions. AutoMigrated. It replaced `lesson_enrollment`
(one course), which `lesson.SeedCourses` copied once and which nothing reads any more.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| profile_id | BIGINT UNSIGNED | N | PK (composite), → `judge_profile.id` | |
| course_id | BIGINT UNSIGNED | N | PK (composite), IDX, → `lesson_course.id` | |
| created_at | DATETIME(3) | N | | |
| track_id | BIGINT UNSIGNED | Y | IDX, → `lesson_track.id` | The track they follow, one per course |

#### `lesson_rating` — `models.LessonRating` · `claoj/models/lesson.go`

A reader's stars for a lesson, one row each; rating again replaces it. Unlisted
profiles are stored but left out of the averages. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| lesson_id | BIGINT UNSIGNED | N | PK (composite), → `lesson.id` | |
| profile_id | BIGINT UNSIGNED | N | PK (composite), → `judge_profile.id` | |
| stars | BIGINT | N | | 1 to 5 |
| updated_at | DATETIME(3) | N | | |

#### `lesson_requirement` — `models.LessonRequirement` · `claoj/models/lesson.go`

Which lessons a lesson builds on; the API refuses cycles. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| lesson_id | BIGINT UNSIGNED | N | PK (composite), → `lesson.id` | |
| requires_id | BIGINT UNSIGNED | N | PK (composite), IDX, → `lesson.id` | |

#### `lesson_track` — `models.LessonTrack` · `claoj/models/lesson.go`

A selection of lessons for one exam or one topic. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| course_id | BIGINT UNSIGNED | N | IDX, → `lesson_course.id` | default 1; never changes |
| slug | VARCHAR(100) | N | UQ | |
| title | VARCHAR(150) | N | | |
| summary | VARCHAR(300) | N | | default `''` |
| note | TEXT | N | | Markdown |
| kind | VARCHAR(10) | N | | `exam` or `topic` |
| after_lesson_id | BIGINT UNSIGNED | Y | → `lesson.id` | everything up to it counts as known |
| position | INT | N | | default 0 |
| is_public | TINYINT(1) | N | | default 0 |
| version | INT | N | | default 1; +1 per save |

#### `lesson_track_item` — `models.LessonTrackItem` · `claoj/models/lesson.go`

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| track_id | BIGINT UNSIGNED | N | PK (composite), → `lesson_track.id` | |
| lesson_id | BIGINT UNSIGNED | N | PK (composite), IDX, → `lesson.id` | |
| level | INT | N | | 1 to 3: in the track from this level up |

#### `exam_category` — `models.ExamCategory` · `claoj/models/exam.go`

A kind of exam in the library. The starting ones are created together with the
permissions `judge.edit_exam` and `judge.publish_exam` (`exam.Seed`). AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| slug | VARCHAR(100) | N | UQ | |
| name | VARCHAR(100) | N | | |
| position | BIGINT | N | | default 0 |

#### `exam` — `models.Exam` · `claoj/models/exam.go`

One paper of a real exam, made of existing problems. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| slug | VARCHAR(100) | N | UQ | |
| name | VARCHAR(150) | N | | |
| category_id | BIGINT UNSIGNED | N | IDX, → `exam_category.id` | |
| year | BIGINT | N | | the year in the exam's name |
| date | DATE | Y | | |
| scope | VARCHAR(15) | N | | empty, `province`, `national` or `international` |
| place | VARCHAR(40) | N | | province code from `claoj/exam/places.go`, only with scope `province` |
| duration | BIGINT | Y | | minutes; of one day when the exam has several |
| source | VARCHAR(200) | N | | default `''` |
| note | TEXT | N | | Markdown |
| original_count | BIGINT | Y | | problems the real exam had, if known |
| cutoffs | TEXT | Y | | JSON list of `{name, score}`, highest first |
| is_public | TINYINT(1) | N | | default 0 |
| published_at | DATETIME(3) | Y | | first publish; never cleared |
| version | BIGINT | N | | default 1; +1 per save |
| created_at | DATETIME(3) | N | | |
| updated_at | DATETIME(3) | N | | |

#### `exam_problem` — `models.ExamProblem` · `claoj/models/exam.go`

The problems of an exam, in order; removed with the problem. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| exam_id | BIGINT UNSIGNED | N | UQ `idx_exam_problem(exam_id, problem_id)`, → `exam.id` | |
| problem_id | BIGINT UNSIGNED | N | IDX, UQ (composite above), → `judge_problem.id` | |
| position | BIGINT | N | | default 0 |
| day | BIGINT | N | | 0 when the exam has no days |
| max_score | DOUBLE | Y | | in the real exam; mock exams count 100 for NULL |

#### `exam_attempt` — `models.ExamAttempt` · `claoj/models/exam_attempt.go`

A student's mock exam. It runs while now is before `ends_at`; at most one per
student does. Scores are not stored: they are worked out from the submissions
between start and end (`claoj/exam/attempt.go`). AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| user_id | BIGINT UNSIGNED | N | IDX (user_id, ends_at), → `judge_profile.id` | **holds `judge_profile.id`** |
| exam_id | BIGINT UNSIGNED | N | IDX, → `exam.id` | the exam may be gone |
| exam_name | VARCHAR(150) | N | | at the start |
| day | BIGINT | N | | 0 when the exam has no days |
| mode | VARCHAR(8) | N | | `practice` or `exam` |
| minutes | BIGINT | N | | time limit |
| own_minutes | TINYINT(1) | N | | the student chose the limit |
| started_at | DATETIME(6) | N | | |
| ends_at | DATETIME(6) | N | IDX (composite above) | finishing early moves it to that moment |
| releasing_at | DATETIME(6) | Y | | when an API replica took over the release of held results |

#### `exam_attempt_problem` — `models.ExamAttemptProblem` · `claoj/models/exam_attempt.go`

The problems and maximum scores an attempt began with. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| attempt_id | BIGINT UNSIGNED | N | PK (attempt_id, problem_id), → `exam_attempt.id` | |
| problem_id | BIGINT UNSIGNED | N | PK (composite above), IDX, → `judge_problem.id` | the problem may be gone |
| position | BIGINT | N | | |
| max_score | DOUBLE | N | | |

#### `exam_held_submission` — `models.ExamHeldSubmission` · `claoj/models/exam_attempt.go`

Submissions whose result nobody may see until an exam mode attempt, or a contest
with delayed results, ends. Their status is `SB` with no result;
`claoj/bridge/exam_release.go` and `contest_release.go` finish them and remove the
row. While there is one, the test cases are shown to nobody, whatever
the status. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| submission_id | BIGINT UNSIGNED | N | PK, → `judge_submission.id` | |
| attempt_id | BIGINT UNSIGNED | N | IDX, → `exam_attempt.id` | 0 when only a contest holds it |
| participation_id | BIGINT UNSIGNED | N | IDX, → `judge_contestparticipation.id` | 0 when only an exam holds it |
| judged | TINYINT(1) | N | | the judge has finished |
| releasing_at | DATETIME(6) | Y | | an API replica is releasing it (contests only) |

#### `contest_mode` — `models.ContestMode` · `claoj/models/contest_mode.go`

Settings that `judge_contest` does not have. No row means none of them.
AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| contest_id | BIGINT UNSIGNED | N | PK, → `judge_contest.id` | |
| strict | TINYINT(1) | N | | rated contests are strict without it |
| delayed_results | TINYINT(1) | N | | |
| counted | VARCHAR(4) | N | | `last` or `best`; `best` without delayed_results |
| unlisted | TINYINT(1) | N | | left out of lists for whoever has not joined |

#### `contest_participation_state` — `models.ContestParticipationState` · `claoj/models/contest_mode.go`

What `judge_contestparticipation` does not have. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| participation_id | BIGINT UNSIGNED | N | PK, → `judge_contestparticipation.id` | |
| strict | TINYINT(1) | N | | of a virtual run, fixed at its start |
| left_at | DATETIME(6) | Y | | left a strict contest for good, or ended a virtual run |

#### `exam_slug` — `models.ExamSlug` · `claoj/models/exam.go`

Former addresses of published exams; they redirect. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| slug | VARCHAR(100) | N | PK | never also in `exam.slug` |
| exam_id | BIGINT UNSIGNED | N | IDX, → `exam.id` | |

#### `exam_suggestion_dismissal` — `models.ExamSuggestionDismissal` · `claoj/models/exam.go`

Suggested exams that an editor hid. The suggestions themselves are worked out
from problem names on request. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| suggestion_key | VARCHAR(64) | N | PK | SHA-256 of the exam name the problems share |
| problem_ids | TEXT | N | | comma-separated; another problem opens the suggestion again |
| created_at | DATETIME(3) | N | | |

#### `user_image` — `models.UserImage` · `claoj/models/user_image.go`

Who uploaded which markdown image, for the "My images" dialog. Images uploaded
before this table existed have no row. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| profile_id | BIGINT UNSIGNED | N | IX, → `judge_profile.id` | uploader |
| url | VARCHAR(255) | N | | public URL or `/api/media/<name>` |
| name | VARCHAR(100) | N | | file name as uploaded, only a label |
| created_at | DATETIME(3) | N | | |

#### `user_preference` — `models.UserPreference` · `claoj/models/user_preference.go`

Choices of a user that have no column in `judge_profile`. No row means every
default. AutoMigrated; read and written through `/api/user/me`.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| profile_id | BIGINT UNSIGNED | N | PK, → `judge_profile.id` | not auto-increment |
| vietnamese_occasions | TINYINT(1) | N | | default 0; show the themes of Vietnamese occasions on the site in English |

### 3.9 Other

#### `moss_result` — **no Go model** · only `scripts/v2_runtime_tables.sql`

Cached MOSS result row. The model this was documented against
(`claoj/api/v2/moss.go`) **does not exist in the tree** — the file is absent, so
nothing in the Go code reads or writes this table today.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| primary_submission_id | BIGINT UNSIGNED | N | IDX (`idx_moss_result_primary_submission_id`) | |
| compared_submission_ids | LONGTEXT | Y | | |
| similarity_url | LONGTEXT | Y | | |
| created_at | VARCHAR(255) | Y | | note: stored as a string, not a DATETIME |

#### Tables removed by `scripts/cleanup_v2_tables.sql`

Not part of the current schema; listed so nobody looks for them.

`judge_profile_roles`, `judge_role_permissions`, `judge_permission`,
`judge_role` (the old migration version), `audit_log`, `refresh_token`,
`password_reset_token`, `email_verification_token`, plus
`judge_contest.max_submissions` and the `judge_problem.suggestion_*` columns.

---

## 4. Known differences / gotchas

- **Zero DRIFT vs. v1 Django** (`docs/schema-audit.md`): every object is either
  pure Django parity or a deliberate v2-only addition; the audit's counts are
  44 OK Django-table models + 9 RETAINED-V2 tables + 4 additive
  `judge_solution` columns.
- **Ownership is procedural now.** The Go DDL guard was deleted on 2026-12-01;
  `models.MigrateV2Owned(db)` runs on every API start and touches only
  `models.V2OwnedModels`. Any *other* schema change must be hand-written SQL in
  `scripts/` — including the v2-only tables that are deliberately kept out of
  that list (`notification`, `totp_device`, `backup_code`, `oauth_user_link`,
  `plagiarism_*`, `profile_avatar`, `judge_commentrevision`,
  `judge_contestclarification`).
- **Two v2 tables squat on Django's reserved `judge_` prefix**:
  `judge_commentrevision` and `judge_contestclarification`. No current Django
  migration claims them, but this must be re-checked before any schema upgrade.
  Django's own equivalents are `django-reversion` and
  `ProblemClarification`-filtered-by-contest.
- **`judge_role` name collision.** `scripts/cleanup_v2_tables.sql` drops a
  `judge_role` table from the deleted v2 migrations (roles/permissions system),
  while `models.JudgeRole` reuses that exact name for v2 judge routing and
  AutoMigrates it. Run the cleanup *before* the first `MigrateV2Owned`, or the
  AutoMigrate will land on the old table's columns.
- **`notification_preference.web_on_streak_reminder`** exists only in the Go model
  and `scripts/v2_runtime_tables.sql`'s `CREATE TABLE` omits it — the column
  arrives only through AutoMigrate.
- **`NOT NULL` columns with no DB default** in the v1 schema break inserts if
  GORM omits them: `judge_profile.is_banned_from_problem_voting`,
  `judge_problemtestcase.batch_dependencies`, `judge_organization.class_required`,
  and the four `judge_contest` tester/hiding booleans. The models carry explicit
  `not null;default:` tags for exactly this reason.
- **`judge_profile_organizations` is v1's sorted-m2m.** `sort_value` is
  `NOT NULL` with no default, so membership must be added via
  `models.AddOrganizationMember` (raw INSERT with `MAX(sort_value)+1`); gorm's
  `Association.Append` writes only the two keys and fails on MariaDB.
- **User ids are profile ids, not `auth_user` ids**, in every v2 feature table
  (`rating_decay`, `user_streak`, `achievement` holders, `contest_registration`,
  `user_restriction`, `burst_flag`, `notification`, …). `judge_ticket.user_id`
  and `judge_ticketmessage.user_id` are also profile ids — which is why those
  relations need `references:ID;belongsTo:User`.
- **Contest ids are ambiguous by design:** `judge_submission.contest_object_id`
  is a generic (content-type style) column, while `judge_contestparticipation`
  and friends use a real `contest_id`.
- **`moss_result` has no model.** `claoj/api/v2/moss.go` does not exist, so the
  table in `scripts/v2_runtime_tables.sql` is orphaned; v2's live plagiarism
  feature uses `plagiarism_result`, and Django's own `judge_contestmoss`
  (`models.ContestMoss`) is mapped but unused by the v2 judging path.
- **Duplicate model declaration:** `claoj/api/v2/comment.go` declares a second,
  unused `CommentRevision` mapping the same `judge_commentrevision` table; call
  sites use `models.CommentRevision`. Dead code, no schema impact.
- **`judge_solution` is a Django-owned table with 4 v2-only columns**
  (`is_official`, `valid_until`, `summary`, `language`) added by ALTER in
  `scripts/v2_runtime_tables.sql`; `summary` was a late addition found during
  the audit.
- **`judge_ticket` allows no linked object** (`content_type_id = 0`), which
  required dropping Django's FK to `django_content_type` in
  `scripts/v2_runtime_tables.sql`.
- **CMS is single-site:** `django_flatpage` has no `site` column in Django 4.2,
  and v2 hardcodes `models.CMSSiteID = 1` rather than modelling `django_site`.

#### `suggestion` — `models.Suggestion` · `claoj/models/suggestion.go`

A problem, exam or organization that a user proposed. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| kind | VARCHAR(12) | N | IDX (kind, state, sent_at) | `problem`, `exam`, `organization`, `org_problems` (an organization asks for the right to create problems) |
| author_id | BIGINT UNSIGNED | N | IDX, → `judge_profile.id` | |
| state | VARCHAR(12) | N | | `waiting`, `accepting`, `changes`, `accepted`, `declined`, `withdrawn` |
| title | VARCHAR(150) | N | | |
| content | LONGTEXT | N | | JSON, `suggestion.Content` |
| contacts | TEXT | N | | JSON; only for the author and reviewers |
| version | BIGINT | N | | +1 per change of its author |
| sent_at | DATETIME(3) | N | | first sent, or sent again after changes |
| decided_by | BIGINT UNSIGNED | Y | → `judge_profile.id` | |
| decided_at | DATETIME(3) | Y | | |
| comment | TEXT | N | | of the last decision |
| spam_at | DATETIME(3) | Y | | two within 90 days stop the author for 30 days |
| claimed_at | DATETIME(3) | Y | | while the draft is being made; void after 15 minutes |
| result_id | BIGINT UNSIGNED | Y | | the problem, exam or organization made; for `org_problems` the organization, from the start |
| result_code | VARCHAR(128) | N | | its code or slug |
| notes | LONGTEXT | N | | JSON: what accepting could not do |
| files_deleted_at | DATETIME(3) | Y | | |
| created_at, updated_at | DATETIME(3) | N | | |

#### `suggestion_file` — `models.SuggestionFile` · `claoj/models/suggestion.go`

Files of suggestions, stored as `data/suggestions/<id>`. Unused ones are deleted
after a day, withdrawn ones too, proofs 30 days after the decision, those of declined
suggestions after 90 days. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | VARCHAR(32) | N | PK | random |
| owner_id | BIGINT UNSIGNED | N | IDX, → `judge_profile.id` | |
| suggestion_id | BIGINT UNSIGNED | Y | IDX, → `suggestion.id` | NULL until a suggestion names it |
| kind | VARCHAR(12) | N | | `pdf`, `archive`, `proof` |
| name | VARCHAR(150) | N | | as the user named it |
| size | BIGINT | N | | |
| sha256 | VARCHAR(64) | N | IDX | |
| report | LONGTEXT | N | | JSON: what was recognised in an archive |
| created_at | DATETIME(3) | N | IDX | |

#### `suggestion_event` — `models.SuggestionEvent` · `claoj/models/suggestion.go`

Who did what to a suggestion. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| suggestion_id | BIGINT UNSIGNED | N | IDX, → `suggestion.id` | |
| actor_id | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| action | VARCHAR(16) | N | | |
| comment | TEXT | N | | |
| created_at | DATETIME(3) | N | | |

#### `suggestion_draft` — `models.SuggestionDraft` · `claoj/models/suggestion.go`

Problems and exams made from a suggestion that were never published. Their
suggester may edit them; publishing or deleting removes the row. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| kind | VARCHAR(12) | N | PK | `problem`, `exam` |
| object_id | BIGINT UNSIGNED | N | PK, → `judge_problem.id` or `exam.id` | |
| suggestion_id | BIGINT UNSIGNED | N | IDX, → `suggestion.id` | |
| author_id | BIGINT UNSIGNED | N | IDX, → `judge_profile.id` | |

#### `organization_right` — `models.OrganizationRight` · `claoj/models/organization_right.go`

A row exists while an organization may create problems of its own. Taking the
right away deletes it. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| granted_by | BIGINT UNSIGNED | Y | → `judge_profile.id` | who gave it |
| granted_at | DATETIME(3) | N | | |

#### `organization_deputy` — `models.OrganizationDeputy` · `claoj/models/organization_role.go`

Deputies of an organization, who are members too. Administrators stay in
`judge_organization_admins`. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| profile_id | BIGINT UNSIGNED | N | PK, IDX, → `judge_profile.id` | |
| appointed_by | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| created_at | DATETIME(3) | N | |  |

#### `organization_setting` — `models.OrganizationSetting` · `claoj/models/organization_role.go`

Settings of an organization that v1 has no column for. No row means the
defaults. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| members_post | TINYINT(1) | N | | all members may write posts |
| is_private | TINYINT(1) | N | | "Private group". Meanwhile `judge_organization.is_unlisted` is 1 and `is_open` is 0 |
| requests_paused | TINYINT(1) | N | | "Do not accept requests to join"; a private one takes none either |
| kept_open | TINYINT(1) | N | | `is_open` from before it became private |
| kept_unlisted | TINYINT(1) | N | | `is_unlisted` from before it became private |

#### `organization_closed` — `models.OrganizationClosed` · `claoj/models/organization_private.go`

Problems and contests that were public until their organization became private.
The row goes when the item is public again. It outlives an erased organization: submissions older than
`closed_at` keep their points (`scoring.CalculatePP`). AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| kind | VARCHAR(8) | N | PK | `problem` or `contest` |
| item_id | BIGINT UNSIGNED | N | PK, → `judge_problem.id` or `judge_contest.id` | |
| organization_id | BIGINT UNSIGNED | N | IDX, → `judge_organization.id` | |
| closed_at | DATETIME(3) | N | |  |
| stays_private | TINYINT(1) | N | | somebody changed who sees the item since, so turning the setting off does not open it |

#### `organization_post_ban` — `models.OrganizationPostBan` · `claoj/models/organization_role.go`

Members who may not write posts in the organization. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| profile_id | BIGINT UNSIGNED | N | PK, → `judge_profile.id` | |
| banned_by | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| created_at | DATETIME(3) | N | |  |

#### `organization_ignored` — `models.OrganizationIgnored` · `claoj/models/organization_role.go`

People whose requests to join are put aside. They are never told. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| profile_id | BIGINT UNSIGNED | N | PK, → `judge_profile.id` | |
| ignored_by | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| ignored_at | DATETIME(3) | N | |  |

#### `organization_invitation` — `models.OrganizationInvitation` · `claoj/models/organization_role.go`

Invitations to join. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| organization_id | BIGINT UNSIGNED | N | IDX (with profile_id), → `judge_organization.id` | |
| profile_id | BIGINT UNSIGNED | N | IDX, → `judge_profile.id` | |
| invited_by | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| state | VARCHAR(12) | N | | `waiting`, `accepted`, `declined`, `withdrawn` |
| sent_at | DATETIME(3) | N | |  |
| expires_at | DATETIME(3) | N | | 30 days later |
| answered_at | DATETIME(3) | Y | |  |

#### `organization_dissolution` — `models.OrganizationDissolution` · `claoj/models/organization_role.go`

Dissolved organizations, hidden until they are restored or erased. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| organization_id | BIGINT UNSIGNED | N | PK, → `judge_organization.id` | |
| dissolved_by | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| dissolved_at | DATETIME(3) | N | |  |
| erase_at | DATETIME(3) | N | IDX | 30 days later |
| erasing_at | DATETIME(3) | Y | | when a replica began to erase it |
| kept | LONGTEXT | N | | JSON: what restoring puts back |

#### `navigation_label` — `models.NavigationLabel` · `claoj/models/navigation_label.go`

The name of a tab of the header in one language. Without a row, the site shows
its own translation or the label of the tab. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| navigation_id | BIGINT UNSIGNED | N | PK, → `judge_navigationbar.id` | |
| language | VARCHAR(7) | N | PK | `en`, `vi` |
| label | VARCHAR(40) | N | | |

#### `permission_group_setting` — `models.PermissionGroupSetting` · `claoj/models/permission_group.go`

The place of a permission group (`auth_group`) among the others and its name
style. A group without a row comes last, by name. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| group_id | BIGINT UNSIGNED | N | PK, → `auth_group.id` | |
| position | BIGINT | N | | 1 is the highest: its style wins |
| style | VARCHAR(10) | N | IDX | key in `display_rank_styles` of `judge_miscconfig`, '' for none |

#### `known_permission` — `models.KnownPermission` · `claoj/models/permission_group.go`

The permissions (`judge.view_ticket`) that were in the catalogue of
`claoj/auth/catalogue.go` when the API last started. One that is not here is new.
AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| codename | VARCHAR(150) | N | PK | |

#### `permission_mark` — `models.PermissionMark` · `claoj/models/permission_group.go`

New permissions that a superuser has yet to grant or dismiss, for groups and
people at a level that includes them. Exactly one of the first two columns is
not 0. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| group_id | BIGINT UNSIGNED | N | PK, → `auth_group.id` | or 0 |
| user_id | BIGINT UNSIGNED | N | PK, → `auth_user.id` | or 0 |
| permission_id | BIGINT UNSIGNED | N | PK, → `auth_permission.id` | |

#### `admin_notice` — `models.AdminNotice` · `claoj/models/suggestion.go`

Mail and Discord messages to the administrators that wait or were sent. Sent
ones are deleted after 30 days. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| kind | VARCHAR(12) | N | IDX (kind, done_at) | `ticket`, `cheating`, or a kind of suggestion |
| title, sender, link | VARCHAR | N | | all that a message holds |
| created_at | DATETIME(3) | N | | |
| claim, claimed_at | VARCHAR(16), DATETIME(3) | | | which replica is sending it; void after 5 minutes |
| mailed_at, posted_at | DATETIME(3) | Y | | by mail, on Discord |
| done_at | DATETIME(3) | Y | | |
| attempts | BIGINT | N | | given up after 5 |
| error | VARCHAR(500) | N | | of the last attempt |

#### `problem_solution` — `models.ProblemSolution` · `claoj/models/problem_solution.go`

Codes that the setters of a problem keep to prove its tests: at most one sample
code and five check codes. Only they see them. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| problem_id | BIGINT UNSIGNED | N | IDX, → `judge_problem.id` | |
| is_main | TINYINT(1) | N | | the sample code |
| name | VARCHAR(60) | N | | of a check code |
| language_id | BIGINT UNSIGNED | N | → `judge_language.id` | |
| source | LONGTEXT | N | | at most 65536 bytes |
| expected | VARCHAR(3) | N | | `AC`, `WA` (any wrong result but too slow) or `TLE` |
| version | BIGINT | N | | counts the saves |
| saved_by_id | BIGINT UNSIGNED | N | → `judge_profile.id` | |
| updated_at | DATETIME(6) | N | | |

#### `problem_solution_run` — `models.ProblemSolutionRun` · `claoj/models/problem_solution.go`

The last judging of such a code. Judges know it as submission 2^40 + id; it is no
row of `judge_submission`. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| id | BIGINT UNSIGNED | N | PK | |
| solution_id | BIGINT UNSIGNED | N | IDX, → `problem_solution.id` | |
| status | VARCHAR(2) | N | IDX | `QU`, `P`, `G`, then `D`, `CE`, `IE` or `AB` |
| fingerprint | VARCHAR(64) | N | | of the language, limits, and the content of tests and checker it was queued with, as `2:<sha256>`; rows without `2:` are from before spec 020 and compared the old way; empty once the code changed |
| error | LONGTEXT | N | | of the compiler or judge |
| created_at, finished_at | DATETIME(6) | N, Y | | |

#### `problem_solution_run_case` — `models.ProblemSolutionRunCase` · `claoj/models/problem_solution.go`

One test of a run. AutoMigrated.

| Column | Type | Null | Key/FK -> target | Notes |
|---|---|---|---|---|
| run_id | BIGINT UNSIGNED | N | PK, → `problem_solution_run.id` | |
| case | BIGINT | N | PK | number of the test |
| batch | BIGINT | Y | | number of its subtask |
| status | VARCHAR(3) | N | | as in `judge_submissiontestcase` |
| time, memory | DOUBLE | N | | seconds, KB |
| feedback | VARCHAR(50) | N | | |

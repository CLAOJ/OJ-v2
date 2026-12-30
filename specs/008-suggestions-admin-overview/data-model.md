# Data Model: Suggestions and Admin Overview

All tables are owned by v2. Every person is a `judge_profile.id`.

## suggestion

| Column | Type | Notes |
|---|---|---|
| id | uint, PK | |
| kind | varchar(12) | `problem`, `exam`, `organization` |
| author_id | uint | who sent it |
| state | varchar(12) | see below; index with kind |
| title | varchar(150) | name of the problem, exam or organization |
| content | longtext | JSON, by kind |
| contacts | text | JSON `[{type, value}]`; empty for organizations |
| version | int | +1 per change by the author; a decision names it |
| sent_at | datetime | last time it was sent; the queue is ordered by it |
| decided_by, decided_at | uint, datetime, null | last decision |
| comment | text | reason or requested changes |
| spam_at | datetime, null | marked as spam |
| claimed_at | datetime, null | while accepting |
| result_id, result_code | uint null, varchar(128) | problem, exam or organization made |
| notes | longtext | JSON list, what accepting could not do |
| files_deleted_at | datetime, null | |
| created_at, updated_at | datetime | |

**States**: `waiting` → `accepting` → `accepted`; `waiting` → `changes` → `waiting`; `waiting` → `declined`; `waiting` or `changes` → `withdrawn`. A failed accept returns it to `waiting`, and so does one that was cut off, after a while; the API shows `accepting` as `waiting`. Undoing a spam mark leaves it declined.

**Content, problem**: `name`, `statement` (Markdown, ≤ 100,000 bytes; the web reads an opened `.md` file into it), `statement_file` {`file`, `link`}, `archive` {`file`, `link`}: tests or a Polygon package, told apart by content, `types` [id], `solution` (≤ 50,000 bytes), `code` (≤ 45,000 bytes), `language`, `note`. A statement or a package is required.

**Content, exam**: `name`, `date`, `category_id` or `category_name`, `paper` {`file`, `link`}, `tests` {`file`, `link`}, `note`, `problems` [`existing`, the code of a problem of the site, or the parts of a problem; `points`; `folder` in the common archive].

**Content, organization**: `name`, `slug`, `about` (≥ 50 characters), `purpose` (≥ 30), `logo`, `proof` file id.

## suggestion_file

| Column | Type | Notes |
|---|---|---|
| id | char(32), PK | random; also the name on disk |
| owner_id | uint, index | uploader |
| suggestion_id | uint, null, index | null until a suggestion names it |
| kind | varchar(12) | `pdf`, `archive` (tests or a Polygon package), `proof` |
| name | varchar(150) | as uploaded, for display and download |
| size | bigint | |
| sha256 | char(64), index | finds the same file sent twice |
| report | text | JSON: what was recognised |
| created_at | datetime | |

Deleted: without a suggestion after 1 day; no longer named by its suggestion, or the suggestion withdrawn, like one without a suggestion; `proof` 30 days and all others 90 days after declining. Proof goes 30 days after accepting too.

## suggestion_event

`id`, `suggestion_id` (index), `actor_id`, `action` (`sent`, `resent`, `changes`, `accepted`, `declined`, `spam`, `spam_undone`, `withdrawn`), `comment`, `created_at`.

## suggestion_draft

`kind` (`problem`/`exam`) and `object_id` as primary key, `suggestion_id`, `author_id` (index). Deleted when the object is published or deleted.

## admin_notice

`id`, `kind` (`ticket`, `cheating`, `problem`, `exam`, `organization`), `title`, `sender`, `link`, `created_at`, `claim`, `claimed_at`, `mailed_at`, `posted_at`, `done_at` (index), `attempts`, `error`. Done rows are deleted after 30 days.

## Permission

`judge.manage_suggestions`, seeded like the exam permissions.

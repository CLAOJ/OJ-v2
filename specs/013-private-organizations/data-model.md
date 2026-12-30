# Data Model

## `organization_setting` (exists, v2) gains

| Column | Type | Meaning |
|---|---|---|
| is_private | bool, not null, default 0 | "Private group" |
| requests_paused | bool, not null, default 0 | "Do not accept requests to join", its own value |
| kept_open | bool, not null, default 0 | `is_open` before it became private |
| kept_unlisted | bool, not null, default 0 | `is_unlisted` before it became private |

No row means the defaults. Requests are paused if `is_private` or `requests_paused` is set.
While `is_private`: `judge_organization.is_open = 0` and `is_unlisted = 1`, and neither can be changed.

## `organization_closed` (new, v2)

What "Private group" closed, to open it again. A row goes away when the setting is turned off, or when somebody changes the visibility of the item. It outlives an erased organization, since the points of outsiders rest on it.

| Column | Type | Meaning |
|---|---|---|
| kind | varchar(8), primary key | `problem` or `contest` |
| item_id | bigint unsigned, primary key | `judge_problem.id` or `judge_contest.id` |
| organization_id | bigint unsigned, not null, index | |
| closed_at | datetime, not null | submissions before it keep their points |

No column holds a user id; who changed a setting is in the audit log.

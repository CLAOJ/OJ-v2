# API: Suggestions and Admin Overview

Errors are `{error, code?, field?, args?}`. What a caller may not know about answers 404.

## Suggesters (signed in, CSRF)

| Route | |
|---|---|
| `GET /suggestions/eligibility` | also for guests: `{signed_in, rating, rated, problem: {ok, reason}, exam: …, organization: {ok, reason, needs_proof}, limits: {waiting, waiting_max, today, today_max, blocked_until}, contacts}`. Reasons: `sign_in`, `not_eligible`, `restricted`, `admin_limit`, `blocked`, `limit_waiting`, `limit_today`, `organization_waiting`, `organization_again` |
| `POST /suggestions/files/chunk` | one slice, as for problem data |
| `POST /suggestions/files` | `{upload_id, chunks, name, kind}` → the file with its report |
| `GET /suggestions/file/:id` | the file; its owner and reviewers of its kind only |
| `GET /suggestions` | own ones |
| `POST /suggestions` | `{kind, content, contacts}` → `{id}`; 429 with the reason as `code`, 409 with `code: duplicate` for the same file or the same content sent twice |
| `GET /suggestion/:id` | own, or any for a reviewer of its kind |
| `PATCH /suggestion/:id` | `{content, contacts, version}`; sends it again |
| `POST /suggestion/:id/withdraw` | |
| `GET /suggestions/slug/:slug` | is an organization address free |

## Reviewers

`judge.manage_suggestions` for problems and exams, `judge.add_organization` for organizations.

| Route | |
|---|---|
| `GET /admin/suggestions?kind=&state=&page=` | the queue, oldest first |
| `POST /admin/suggestion/:id/decision` | `{action: changes\|decline\|spam\|undo_spam, comment, version}` |
| `POST /admin/suggestion/:id/accept` | problem: `{version, code, name?, points?, group_id?}`; exam (the year comes from its date): `{version, slug, category_id?, new_category?, problems: [{code, points, pages}]}`; organization: `{version, slug}` → `{result_id, result_code, notes}` |

Exams may create a category only with `judge.publish_exam`, as today; otherwise the reviewer chooses one.

## Overview

| Route | |
|---|---|
| `GET /admin/overview?days=7\|30` | `{waiting: [{kind, count, items: [{title, sender, since, link}], link}], reminders: [...], trends?, failed_notices?}`; only the kinds the caller may handle; trends for superusers |
| `GET /organization/:id/overview?days=` | those who may edit the organization: `{trends, clarifications, shortcuts}` |

## Changed

- `GET /problems/suggest`: reviewers see all, other holders of the permission only their own.
- `GET`/`PATCH /admin/exam/:id`: also for the suggester of that draft. `GET /exam-choices`: categories and provinces for the form.
- `PATCH /admin/problem/:code` and problem data: fewer fields for the suggester of a draft (research R5).

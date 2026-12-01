# User restrictions (partial and timed bans)

Date: 2026-12-02. Status: approach A approved in conversation; doc pending review.

## Why

Today an admin has two tools: a ban, which deactivates the whole account permanently,
and mute, which blocks comments permanently. Neither has an end date, and there is
nothing in between. The trigger was a user (TC___CTVG) farming achievements by pasting
AI solutions in bulk: the right response is "no submitting for 7 days" or "practice,
but earn nothing", not deleting the account. Project 2 (burst flagging,
`2026-12-02-burst-flagging-design.md`) uses these restrictions as its admin actions,
so this ships first.

## Goals

- Restrict one capability or the whole account, for a set time or permanently.
- Every restriction records kind, reason, start, end, who issued it, who lifted it.
- Restrictions end on their own at their end time.
- The user sees what is restricted, why, and until when; partially restricted users
  can appeal through a ticket.
- Admins see a user's full restriction history to escalate repeat offences.

## Non-goals

- Organization admins restricting users inside their organization.
- Profile (avatar/bio) restrictions, ticket bans, submit rate limits ("N per hour").
- IP or device bans.

## Anti-goals

- A partial restriction that blocks the user's appeal ticket.
- Silent restrictions: the user must always be able to see why an action is refused.
- Breaking the existing ban: the login gate and `ban_reason` message keep working.

## Current state

- Ban: `UserService.BanUser` (`claoj/service/user/user_service.go`) sets
  `is_unlisted=1, mute=1, ban_reason, api_token=NULL` on `judge_profile` and
  `auth_user.is_active=0`; `AdminUserBan` also revokes sessions. `RejectInactive`
  (`claoj/api/v2/auth/login_gates.go`) shows `ban_reason` at login. The `day` field in
  the ban request is accepted and ignored (no expiry column).
- Mute: `judge_profile.mute`, checked by `commentVoiceDenied` (`api/v2/comment.go`)
  and blog voting (`api/v2/blog.go`).
- `judge_submission.is_archived` (v1 semantics) already removes a submission from
  points (`scoring/pp.go`), solved lists and the public submission list, but the
  achievement rules (`claoj/achievement/rules*.go`) do not filter on it.

## Kinds

| kind | blocks | routes (`claoj/api/router.go`) |
|---|---|---|
| `warning` | nothing; recorded notice only | — |
| `submit` | practice submissions | `POST /problem/:code/submit` when not a contest submission |
| `contest` | contest participation | `POST /contest/:key/join`, `/register`, and contest submits |
| `comment` | comments, comment/blog votes, clarifications (today's mute) | `POST /comments`, `/comment/:id*`, `/blog/:id/vote`, `/contest/:key/clarifications*` |
| `post` | content creation | `POST /blogs`, `PATCH /blog/:id`, `/organization/:id/blog-posts`, `/problems/suggest`, `POST /organizations` |
| `no_rewards` | nothing blocked; new ACs earn no points/badges, user hidden from rankings | handled at AC time, see below |
| `full` (timed) | every write except appeal tickets, password/2FA, data export, notifications; user can log in and read | all `protected`/`admin` write routes via an allowlist |
| `full` (permanent) | login (exactly today's ban) | login gate |

A user can hold several active restrictions of different kinds at once.

## Approaches considered

- **A. `user_restriction` table + route middleware (chosen).** History, per-kind
  reason, escalation view, auto-expiry by end time.
- B. Expiry columns on `judge_profile` (`submit_banned_until`, ...). Less code, but no
  history and one reason per kind; rejected because repeat offenders need history.
- C. Removing Django permissions. No expiry or reason; rejected.

## Design

### Data

New v2-owned table `user_restriction` (add to `scripts/v2_runtime_tables.sql` and the
model/schema-parity tests like other v2 tables):

`id, user_id (judge_profile.id), kind, reason (text), starts_at, ends_at (NULL =
permanent), issued_by (judge_profile.id, NULL for migrated rows), lifted_at NULL,
lifted_by NULL, source ("manual", "migrated", "burst_flag:<id>"), created_at`,
index `(user_id, kind, ends_at)`.

A restriction is **active** when `lifted_at IS NULL AND starts_at <= now AND
(ends_at IS NULL OR ends_at > now)`.

### Enforcement

- `restriction.Active(profileID, kind) (*Restriction, bool)`: one indexed query.
- Middleware `RequireUnrestricted(kind)` on the routes in the table. Refusal is
  403 `{"error":"restricted","kind":..,"reason":..,"ends_at":..}` so the web client can
  show one consistent message.
- Contest vs practice submit: **virtual participations count as practice.** A submit
  in a live participation checks `contest`; a submit in a virtual participation or
  outside any contest checks `submit`. `contest` blocks joining/registering for live
  contests only; `submit` also blocks starting a virtual participation.
- API tokens go through the same middleware (no bypass via the API).

### Mapping to existing flags (compatibility)

Older code reads `mute`, `is_active`, `ban_reason`, `is_unlisted`. Keep them in sync
instead of rewriting every reader:

- **Flag ownership.** Each restriction row stores which profile flags it changed and
  their previous values (`flags_before` JSON). Ending a restriction restores only the
  flags it changed, and only when no other active restriction needs them. Flags set
  by other paths (soft delete, direct `is_active`/`is_unlisted` edits in
  `AdminUserUpdate`) are never touched; those edits stay as they are.
- `comment` active ⇔ `judge_profile.mute = 1`.
- Name style via `display_rank` (styles in `api/v2/name_styles.go`, editable by admins
  in the existing name-style settings):
  - `full` (timed or permanent) sets `display_rank = 'banned'` (🚫, struck through,
    as banned users show today).
  - `submit`, `contest`, `comment`, `post` set `display_rank = 'restricted'`, a new
    default style (⛔ prefix, grey colour).
  - `warning` and `no_rewards` leave the name unchanged (`no_rewards` is meant to be
    quiet).
  - `banned` wins over `restricted`. The previous rank (e.g. `teacher`, `tst24`) is
    stored in `flags_before` and restored when the last restriction needing a style
    ends.
- Permanent `full` active ⇔ `auth_user.is_active = 0`, `is_unlisted = 1`,
  `ban_reason` = reason, API token dropped, sessions revoked (exactly today's
  `BanUser`).
- Timed `full` active ⇔ `is_unlisted = 1` and `mute = 1`; the account stays active.
  A middleware on the `protected` group refuses every non-GET request except an
  allowlist: `POST /tickets`, `POST /ticket/:id/message`, `/auth/password/change`,
  `/auth/totp/*`, `/auth/webauthn/*`, `/auth/revoke-all-sessions`,
  `/user/export/request`, `/notifications/*`, logout. Turning a timed `full` into a
  permanent one (or the reverse) switches between the two mappings.
- `no_rewards` does **not** touch `is_unlisted` (that flag also hides the user from
  user, organization, rating and streak lists, and `register.go`/`verify.go` read it
  as a ban marker). Archived ACs already earn no points, so points rankings drop them
  without a flag.
- A periodic job (every minute, existing asynq setup) applies the end of expired
  restrictions: reactivates the account for an ended `full`, clears `mute`, clears
  `is_unlisted` — each only when no other active restriction still needs that flag.
  Lifting early by an admin runs the same code.
- Migration: every banned profile (`ban_reason` set and account inactive) gets a
  permanent `full` row that owns `is_active`, `is_unlisted`, `mute` and
  `display_rank`; lifting it clears `mute` as `UnbanUser` does today. Profiles with
  `mute=1` that are **not** banned get a permanent `comment` row.
- `AdminUserBan`/`AdminUserUnban` and the mute toggle in `AdminUserUpdate` become thin
  wrappers that create/lift rows, so old admin UI paths keep working; the ignored `day`
  field now sets `ends_at`.

### `no_rewards`

While active, each new **practice** AC of the user (virtual participations count as
practice; live contest ACs are left alone) is
marked `is_archived = 1` at grading time
(in `afterAccepted`, `claoj/bridge/handler.go`), before achievements run. With the
achievement change below, the AC then counts for nothing. Ending the restriction does
not un-archive; an admin can unarchive through the existing submission edit.

### Achievements must respect `is_archived`

Shared with project 2. Every rule in `achievement/rules.go` and `rules_problem.go`
that reads `judge_submission` adds `is_archived = 0`. A new
`achievement.Recompute(db, profileID)` sets each level to exactly the current value
(may lower it, deletes rows that fall to level 0, sends no notifications) — the
existing `Check` only raises. For "first solver" badges (`pioneer`), archiving an AC
also re-checks the problem's new first solver, who gets the normal unlock
notification (it is a gain for them).

**Rollout backfill:** when the `is_archived = 0` filter ships, run `Recompute` once for
every profile, without notifications, so badges earned from already-archived (v1)
submissions are removed. Achievements launched 2026-12-01, so few users have seen
theirs yet.

### Durations

Admin picks: 24h, 3d, 7d, 30d, custom date, permanent. Default 7d for partial kinds,
permanent for `full`.

### User-facing

- Banner for a logged-in user with an active partial restriction: kind, reason, end
  date, **Appeal** button.
- Appeal opens a ticket pre-linked to the restriction.
- Notification to the user when a restriction is issued, extended or lifted.
- Timed `full`: the user can log in, sees the banner with reason and end date, and
  can appeal through a ticket like any partial restriction.
- Permanent `full` blocks login, as today: the login error shows the reason. There is
  no in-app appeal for it.

### Admin-facing

- User admin page: "Restrictions" section — active ones with Lift, history with
  issuer/lifter, and an Add form (kind, duration, reason).
- Audit log entries through the existing `middleware.Audit()`.
- Permission: new `judge.restrict_user`, granted wherever ban rights are today;
  `authorizeAccountAction` rules apply (no restricting yourself, staff hierarchy).

## Left to the builder

Caching of `Active`, banner UI, i18n strings (vi/en), how the ticket links to the
restriction, admin page layout.

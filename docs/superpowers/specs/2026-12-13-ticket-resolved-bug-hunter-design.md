# Ticket "Resolved" state + Bug Hunter achievement

Approved 2026-12-13.

## Why
Reward users whose tickets turn out to be correct bug reports. Tickets get a
PR-like state (Open / Closed / Resolved); each Resolved ticket counts toward a
new achievement, **Bug Hunter**.

## Goals
- Three visible ticket states: **Open**, **Closed**, **Resolved**.
- Achievement `bug_hunter` = number of the user's Resolved tickets, tiered.

## Non-goals / anti-goals
- No schema change: v1 data must keep meaning the same thing.
- No new permission: whoever may mark a ticket contributive today may resolve it.
- A reporter must not be able to resolve their own ticket (existing v1 rule).

## Approach (picked)
Derive the state from the two existing columns instead of adding a status
column:

| State    | is_open | is_contributive |
|----------|---------|-----------------|
| Open     | 1       | 0 (or 1, legacy) |
| Closed   | 0       | 0               |
| Resolved | 0       | 1               |

`is_contributive` is v1's "this ticket was useful" flag; it already awards
`ticketContributionPoints` contribution points (`AdminTicketSetContributive`,
`claoj/api/v2/ticket.go`). Prod on 2026-12-13: 31 contributive tickets from
11 users, top user 11.

Rejected: a new `status` column (migration + keeping two flags in sync, for no
behaviour the derived state can't express).

## Behaviour
- Admin ticket page: the open/close toggle and contributive control become one
  Open / Closed / Resolved selector.
  - -> Resolved: `is_open=0`, `is_contributive=1`, award contribution points
    (same delta logic as today).
  - Resolved -> Open/Closed: `is_contributive=0`, take the points back, set
    `is_open` accordingly.
  - Open <-> Closed: only `is_open` changes.
- API: ticket list/detail responses expose a derived `status`
  (`open`/`closed`/`resolved`) next to the existing fields; user-facing ticket
  pages show it as a badge.
- Achievement `bug_hunter` (vi "Thợ săn lỗi", en "Bug Hunter"): value = count
  of the profile's tickets with `is_contributive=1 AND is_open=0`; levels
  1 / 5 / 15 / 30. Re-evaluated for the ticket's creator whenever a ticket's
  state changes, and included in the existing backfill so the 11 users get it
  on deploy.

## Left to the builder
- Exact endpoint shape (new `POST /admin/ticket/:id/status` vs. extending the
  existing toggle/set-contributive handlers) — keep the old endpoints working.
- Achievement event name and how it plugs into `achievement/rules.go` /
  `seed.go`, following the existing patterns; icon/copy style per the other
  built-in badges.

## Follow-up (after ship, on request)
Mark the 14 closed v1 tickets that pi's 2026-12-13 review found to be real
bugs (41, 80, 94, 98, 99, 104, 110, 116–121, 125) as Resolved.

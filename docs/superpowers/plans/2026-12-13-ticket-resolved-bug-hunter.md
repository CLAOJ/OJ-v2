# Ticket Resolved state + Bug Hunter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Tickets show Open / Closed / Resolved; each Resolved ticket counts toward a new tiered `bug_hunter` achievement.

**Architecture:** Resolved = `is_open=0 AND is_contributive=1` on the existing `judge_ticket` row (no schema change). One backend helper applies a state change (flags + contribution points + achievement check) and is shared by a new `POST /admin/ticket/:id/status` and the two existing endpoints. The frontend derives the status from `is_open`/`is_contributive`, which every ticket response already carries.

**Tech Stack:** Go (gin, gorm, testify, sqlite in tests) in `claoj/`; Next.js + react-query + next-intl + jest in `claoj-web/`.

**Spec:** `docs/superpowers/specs/2026-12-13-ticket-resolved-bug-hunter-design.md`

## Global Constraints

- No schema change; `judge_ticket` keeps `is_open` / `is_contributive` exactly as v1 meant them.
- Achievement key `bug_hunter`; vi name "Thợ săn bug", en name "Bug Hunter"; levels `1, 5, 15, 30`; icon `Bug`.
- Value = count of the profile's tickets with `is_contributive = 1 AND is_open = 0`.
- Same permission as today's set-contributive (editor group + `RequireTicketAccess`); the creator may not resolve their own ticket unless they have `judge.change_ticket` (existing rule, keep its error text "you cannot vote your own ticket").
- Old endpoints `/admin/ticket/:id/toggle` and `/admin/ticket/:id/set-contributive` keep their request/response shapes.
- Contribution points: +`ticketContributionPoints` when a ticket becomes contributive, the same amount back when it stops being contributive — never twice for the same transition.
- Deviation from spec, builder's call: no new `status` field in API responses; the web derives it (`is_open`, `is_contributive` are already in every ticket payload).

## Review Focus

- Setting the status a ticket already has (Resolved → Resolved) must not award points again.
- Resolved → Open must take the points back and drop the ticket from the count (the badge itself is never lowered — `achievement.Check` only raises; that is intended).
- Closing a legacy open+contributive ticket via the old toggle makes it Resolved: the achievement must be re-checked there too, not only in the new endpoint.
- Ticket creators who have no AC and no rating still get the badge from the one-off backfill (the generic backfill only visits AC/rated users).
- Unknown status string → 400, nothing changed.

---

### Task 1: `bug_hunter` achievement + one-off backfill

**Files:**
- Modify: `claoj/achievement/engine.go` (event type + `eventKind`)
- Modify: `claoj/achievement/rules.go` (rule row + value func)
- Modify: `claoj/achievement/seed.go` (catalogue row)
- Modify: `claoj/achievement/sweep.go` (one-off backfill)
- Modify: `claoj/main.go` (call the one-off next to `RecomputeAllOnce`)
- Modify: `claoj-web/src/components/achievements/icons.ts` (add `Bug` from lucide-react to the import and `ACHIEVEMENT_ICONS`)
- Test: `claoj/achievement/rules_ticket_test.go` (new)

**Interfaces:**
- Produces: `type EventTicket struct{ ProfileID uint }` (kind `"ticket"`); `const BugHunterKey = "bug_hunter"`; `func BackfillBugHunterOnce(db *gorm.DB) error` guarded by misc_config key `achievement_bug_hunter_backfill`.

- [ ] **Step 1: Write the failing tests** in `rules_ticket_test.go` using `setupAchDB` / `mkUser` (AutoMigrate `models.Ticket` in the test if `setupAchDB` does not):

```go
func TestBugHunter_CountsResolvedOnly(t *testing.T)
// profile p: tickets (open=0,contrib=1)x2, (open=1,contrib=1)x1, (open=0,contrib=0)x1
// Check(db, p.ID, EventTicket{ProfileID: p.ID}, false)
// => user_achievement for bug_hunter exists with Level == 1  (value 2: 1 <= 2 < 5)

func TestBugHunter_LevelTwoAtFive(t *testing.T)
// 5 resolved tickets => Level == 2

func TestBugHunter_BackfillOnceReachesNonSolvers(t *testing.T)
// profile with 1 resolved ticket and NO submissions/rating
// BackfillBugHunterOnce(db) => badge Level 1; misc key set to "1";
// second call is a no-op (delete the badge row, call again, still absent)
```

- [ ] **Step 2: Run** `cd claoj && go test ./achievement/ -run BugHunter -count=1` — Expected: FAIL (undefined `EventTicket`).

- [ ] **Step 3: Implement**
  - `EventTicket` + `isEvent()` + `"ticket"` in `eventKind`.
  - Rule row `{key: BugHunterKey, events: []string{"ticket", "backfill"}, value: bugHunterValue}`; `bugHunterValue` = `COUNT(*) FROM judge_ticket WHERE user_id = ? AND is_contributive = 1 AND is_open = 0` via `scanInt`.
  - Catalogue row: `{"bug_hunter", "Thợ săn bug", "Bug Hunter", "Số báo lỗi của bạn được xác nhận là đúng", "Your bug reports confirmed as real", "Bug", "#d10000", false, levels(1, 5, 15, 30)}`.
  - `BackfillBugHunterOnce`: return if misc key exists; for each `DISTINCT user_id FROM judge_ticket WHERE is_contributive=1 AND is_open=0` call `Check(db, id, EventTicket{ProfileID: id}, false)`; then set the key (same `FirstOrCreate` pattern as `Sweep`).
  - `main.go`: inside the existing goroutine after `RecomputeAllOnce`, call `BackfillBugHunterOnce`, logging errors the same way.
  - `icons.ts`: add `Bug`.

- [ ] **Step 4: Run** `go test ./achievement/ -count=1` — Expected: all PASS (seed tests included).

- [ ] **Step 5: Commit** `feat(achievement): bug_hunter badge for resolved tickets`

---

### Task 2: Ticket state helper + `POST /admin/ticket/:id/status`

**Files:**
- Modify: `claoj/api/v2/ticket.go` (helper, new handler, route both old handlers through the helper)
- Modify: `claoj/api/router.go:184-185` (add `editor.POST("/admin/ticket/:id/status", v2.RequireTicketAccess(), v2.AdminTicketSetStatus)`)
- Modify: `docs/openapi/openapi.yaml` (document the new endpoint next to set-contributive)
- Test: `claoj/api/v2/ticket_status_test.go` (new)

**Interfaces:**
- Consumes: `achievement.EventTicket`, `achievement.Check` (Task 1).
- Produces: `func applyTicketState(ticket *models.Ticket, isOpen, isContributive bool) error` — one transaction: points delta (only when `is_contributive` flips), save both flags; after commit `achievement.Check(db.DB, ticket.UserID, achievement.EventTicket{ProfileID: ticket.UserID}, true)` (log, don't fail the request, on achievement error). Handler `AdminTicketSetStatus`: body `{"status": "open"|"closed"|"resolved"}` → maps to (1,0) / (0,0) / (0,1); response `{"message": "ticket status updated", "status": <s>, "is_open": .., "is_contributive": ..}`.

- [ ] **Step 1: Write the failing tests** (sqlite fixture in the style of `ticket_problem_filter_test.go`; use the superuser router helper so permissions pass):

```go
TestTicketStatus_ResolveAwardsPointsOnce      // open ticket -> "resolved": is_open=false, is_contributive=true, creator contribution_points += ticketContributionPoints; "resolved" again: points unchanged
TestTicketStatus_ReopenTakesPointsBack        // resolved -> "open": is_contributive=false, is_open=true, points back to start
TestTicketStatus_InvalidStatus400             // "fixed" -> 400, row unchanged
TestTicketStatus_CreatorCannotResolveOwn      // creator without judge.change_ticket -> 400 "you cannot vote your own ticket"
TestTicketStatus_ResolveGrantsBugHunter       // after resolve, user_achievement row for key bug_hunter exists for the creator (seed achievements in the fixture)
TestTicketToggle_ClosingContributiveChecksBadge // open+contributive ticket, old toggle -> closed; bug_hunter row now exists
```

- [ ] **Step 2: Run** `cd claoj && go test ./api/v2/ -run 'TicketStatus|TicketToggle' -count=1` — Expected: FAIL (undefined handler).

- [ ] **Step 3: Implement** `applyTicketState` and `AdminTicketSetStatus` in `ticket.go`; make `AdminTicketToggleOpen` call `applyTicketState(&t, !t.IsOpen, t.IsContributive)` and `AdminTicketSetContributive` call `applyTicketState(&t, t.IsOpen, req.IsContributive)` (keep its self-vote check and response shape). Register the route and document it in openapi.

- [ ] **Step 4: Run** `go vet ./... && go test ./api/v2/ ./achievement/ -count=1` — Expected: all PASS.

- [ ] **Step 5: Commit** `feat(ticket): Open/Closed/Resolved status endpoint`

---

### Task 3: Web — status selector and badges

**Files:**
- Create: `claoj-web/src/lib/ticketStatus.ts`
- Modify: `claoj-web/src/lib/adminApi.ts` (`adminTicketApi.setStatus`)
- Modify: `claoj-web/src/app/[locale]/admin/tickets/[id]/page.tsx:365-386, 560-585` (replace the two buttons with a 3-way selector)
- Modify: `claoj-web/src/app/[locale]/admin/tickets/page.tsx:250-260, 303` (badge)
- Modify: `claoj-web/src/app/[locale]/ticket/[id]/page.tsx:160, 190` (badge)
- Modify: `claoj-web/src/app/[locale]/tickets/page.tsx`, `claoj-web/src/app/[locale]/problem/[code]/tickets/page.tsx` (badge where open/closed is shown)
- Modify: `claoj-web/src/i18n/en.json`, `claoj-web/src/i18n/vi.json`
- Test: `claoj-web/__tests__/lib/ticketStatus.test.ts` (new)

**Interfaces:**
- Consumes: `POST /admin/ticket/:id/status` (Task 2).
- Produces: `export type TicketStatus = 'open' | 'closed' | 'resolved'`; `export function ticketStatus(t: { is_open: boolean; is_contributive: boolean }): TicketStatus` (closed+contributive → resolved; any open → open; else closed); `adminTicketApi.setStatus(id: number, status: TicketStatus)`.

- [ ] **Step 1: Write the failing test**

```ts
expect(ticketStatus({ is_open: true,  is_contributive: false })).toBe('open');
expect(ticketStatus({ is_open: true,  is_contributive: true  })).toBe('open');
expect(ticketStatus({ is_open: false, is_contributive: false })).toBe('closed');
expect(ticketStatus({ is_open: false, is_contributive: true  })).toBe('resolved');
```

- [ ] **Step 2: Run** `cd claoj-web && npx jest __tests__/lib/ticketStatus.test.ts` — Expected: FAIL (module not found).

- [ ] **Step 3: Implement** the helper, `setStatus`, and the UI: admin detail shows three buttons (Open / Closed / Resolved), the current one highlighted, click → `setStatus` mutation invalidating `['admin-ticket', id]`. Badges: Open (existing warning style), Closed (muted), Resolved (success/primary with `CheckCircle2`). i18n keys under the existing ticket namespaces, en "Open"/"Closed"/"Resolved", vi "Đang mở"/"Đã đóng"/"Đã giải quyết"; reuse existing open/closed keys where they exist. Drop the now-unused `toggleOpen`/`setContributive` mutations from the detail page only (keep the API client functions).

- [ ] **Step 4: Run** `npx jest __tests__/lib/ticketStatus.test.ts && npx tsc --noEmit && npm run lint` — Expected: PASS, no type or lint errors.

- [ ] **Step 5: Commit** `feat(web): ticket Open/Closed/Resolved status`

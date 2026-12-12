# Admin Fixes Part 5 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the non-blocking follow-ups left after admin fixes part 4.

**Architecture:** Every change is in `claoj-web/`. Task 1 is a guard in the shared focus-trap hook. Task 2 adds one small hook, `useGuardedClose`, and wires it into the four pop-ups that have input. Tasks 3 and 4 are local page fixes.

**Tech Stack:** Next.js 16, React 19, Tailwind v4, next-intl (en/vi), React Query v5, jest + Testing Library.

**Spec:** follow-up list in `claoj-web/.ui-design/reviews/admin-live-20261212.md` and the part 4 final review (`docs/superpowers/plans/2026-12-12-admin-fixes-4.md`).

## Global Constraints

- Work in `F:/Coding/CLAOJ/OJ-v2`, branch `fix/admin-5`. No worktrees. Do not touch `OJ/` (v1).
- Every new UI string goes in both `src/i18n/en.json` and `src/i18n/vi.json`; `node scripts/check-i18n.mjs` must pass.
- Vietnamese copy is natural Vietnamese, not word-for-word English.
- Run from `claoj-web/`: `npx jest <files>`, then `npx tsc --noEmit` and `npx eslint <changed files>` before each commit.
- One commit per task. Commit with a heredoc (`git commit -F - <<'EOF'`).
- Never push.

## Review Focus

1. A phone menu or admin drawer left open, then the window widened to desktop: Tab and Escape must work normally on the page.
2. A pop-up opened and closed with no edits must close at once, with no prompt.
3. Escape on the "discard changes?" confirm must close only the confirm and leave the pop-up open with its edits.
4. `/admin/judges/abc` and `/admin/tickets/abc` must show "not found" and send no API request.
5. Typing fast in the licenses or navigation-bars search must leave the list matching the last term.

---

### Task 1: Focus trap ignores a hidden container

**Files:**
- Modify: `claoj-web/src/hooks/useFocusTrap.ts`
- Test: `claoj-web/__tests__/hooks/useFocusTrap.test.ts`

The trap keeps listening on `document`. When its container is hidden by CSS (drawer `lg:hidden`, phone menu past its breakpoint) it still runs `preventDefault()` on every Tab and calls `onEscape`. Fix both handlers (`handleEscape`, `handleTabKey`): return early, without `preventDefault`, when the container is not painted while the document has layout. Reuse the existing `hasLayout`/`isPainted` helpers: "document has layout" = `hasLayout(document.body)`; "container hidden" = `container.getClientRects().length === 0`.

- [ ] **Step 1: Write failing tests**

In jsdom, mock `document.body.getBoundingClientRect` to return a 1024×768 rect (layout available) and the container's `getClientRects` to return `[]` (hidden).

- `it('lets Tab through when the trap container is hidden')`: an active trap with focusable children; fire `keydown` Tab on `document`; expect `event.defaultPrevented === false`.
- `it('ignores Escape when the trap container is hidden')`: expect `onEscape` not called.
- `it('still traps when the container is painted')`: container `getClientRects` returns one rect; Tab from the last element wraps to the first (`defaultPrevented === true`).

- [ ] **Step 2:** `npx jest __tests__/hooks/useFocusTrap.test.ts` → the two "hidden" tests FAIL.
- [ ] **Step 3:** Add the guard to both handlers.
- [ ] **Step 4:** Run `useFocusTrap`, `Dialog`, `AdminShell` and `MobileMenu` tests (`npx jest __tests__/hooks/useFocusTrap.test.ts __tests__/components/Dialog.test.tsx __tests__/components/AdminShell.test.tsx`, plus any test file matching `MobileMenu`). All pass.
- [ ] **Step 5:** Commit `fix(web): focus trap releases Tab and Escape when its container is hidden`.

---

### Task 2: Ask before discarding edits in admin pop-ups

**Files:**
- Create: `claoj-web/src/hooks/useGuardedClose.ts`
- Modify: `claoj-web/src/app/[locale]/admin/contests/tags/page.tsx` (tag form dialog, ~:255-300)
- Modify: `claoj-web/src/components/admin/OrganizationEditModal.tsx`
- Modify: `claoj-web/src/app/[locale]/admin/problems/[code]/data/page.tsx` (test-case editor, ~:328-380)
- Modify: `claoj-web/src/app/[locale]/admin/tickets/[id]/page.tsx` (assign dialog, ~:700-760)
- Modify: `claoj-web/src/i18n/en.json`, `claoj-web/src/i18n/vi.json`
- Test: `claoj-web/__tests__/hooks/useGuardedClose.test.tsx`; keep `__tests__/app/adminContestTagsDialog.test.tsx` green; extend `claoj-web/__tests__/components/ProblemDataTestCaseEditor.test.tsx`

**Interfaces:**
- Produces: `useGuardedClose(dirty: boolean, close: () => void): () => Promise<void>`. When not dirty it calls `close()` at once. When dirty it awaits `useConfirm()` (`@/components/providers/ConfirmProvider`, signature `confirm(message, { variant, title, confirmText })`) with `variant: 'warning'`, and calls `close()` only on `true`.
- New keys under `Common`: `discardTitle`, `discardMessage`, `discardConfirm`.
  - en: "Discard changes?", "Your changes in this window have not been saved.", "Discard"
  - vi: "Bỏ thay đổi?", "Các thay đổi trong cửa sổ này chưa được lưu.", "Bỏ thay đổi"

Each pop-up routes **every** close path (Dialog `onOpenChange(false)` from Escape/backdrop, the header `DialogClose`, the footer Cancel button) through the guarded close. Closing after a successful save stays unguarded.

What "dirty" means:
- Contest tag form: `name`, `color`, `description` or `contestIds` differ from the values the form opened with.
- Organization: `OrganizationForm`'s `form` differs from the form it was seeded with (compare with `JSON.stringify`). The dirty state lives in the child, so add the prop `onDirtyChange?: (dirty: boolean) => void` to `OrganizationForm`; the parent keeps it in state and guards its `onOpenChange`.
- Test-case editor: `viewingContent.data !== null` (the draft exists only after typing).
- Ticket assignment: the sorted `selectedAssignees` differ from the ticket's current assignee ids.

- [ ] **Step 1: Write failing tests**

`__tests__/hooks/useGuardedClose.test.tsx` (mock `useConfirm` to return a `jest.fn()` resolving to the test's answer; mock `next-intl`):
- `it('closes at once when clean')`: `close` called, confirm not called.
- `it('asks and closes when dirty and confirmed')`: confirm resolves `true` → `close` called once.
- `it('stays open when dirty and the user cancels')`: confirm resolves `false` → `close` not called.

In `ProblemDataTestCaseEditor.test.tsx`, change the existing Escape test: the `useConfirm` mock returns a `jest.fn()` resolving `false`. Type, press Escape, and expect the dialog **still open** with the textbox value `'4 5'` and confirm called once. Add `it('closes on Escape without asking when nothing was typed')`: the dialog closes and confirm is not called.

- [ ] **Step 2:** `npx jest __tests__/hooks/useGuardedClose.test.tsx __tests__/components/ProblemDataTestCaseEditor.test.tsx` → FAIL (module missing / dialog closed).
- [ ] **Step 3:** Implement the hook, add the i18n keys, and wire the four pop-ups.
- [ ] **Step 4:** Run the two test files above, `node scripts/check-i18n.mjs`, `npx tsc --noEmit`, and eslint on the changed files. All pass.
- [ ] **Step 5:** Commit `feat(web): confirm before discarding edits in admin pop-ups`.

---

### Task 3: Non-numeric id shows "not found"

**Files:**
- Modify: `claoj-web/src/app/[locale]/admin/judges/[id]/page.tsx` (~:40-60 and the error branch)
- Modify: `claoj-web/src/app/[locale]/admin/tickets/[id]/page.tsx` (query setup and the error branch ~:432)
- Test: `claoj-web/__tests__/app/adminDetailBadId.test.tsx`

Today `/admin/judges/abc` calls the API, gets a 400, and shows a Retry that can never work. Compute `const validId = /^\d+$/.test(id);`, pass `enabled: validId` to the detail query (and to any other query on that page keyed by the id), and render the existing not-found view when `!validId`. Put the check before the loading and error branches.

- [ ] **Step 1: Write failing tests**

Mock `useParams` → `{ id: 'abc' }` and the admin API modules as `jest.fn()`. For each page:
- `it('judge page: shows not found for a non-numeric id and never calls the API')`: expect the en text of `judgeDetail`'s not-found title, and the detail API mock not called.
- `it('ticket page: shows not found for a non-numeric id and never calls the API')`: expect the en `notFoundTitle` text, and the detail API mock not called.

- [ ] **Step 2:** Run the test → FAIL.
- [ ] **Step 3:** Implement in both pages.
- [ ] **Step 4:** Run the test plus `npx tsc --noEmit` → PASS.
- [ ] **Step 5:** Commit `fix(web): admin judge/ticket pages show not found for non-numeric ids`.

---

### Task 4: Stale search guard on licenses and navigation bars; drop the inert 1400px cap

**Files:**
- Modify: `claoj-web/src/app/[locale]/admin/licenses/page.tsx` (`loadLicenses`, ~:62)
- Modify: `claoj-web/src/app/[locale]/admin/navigation-bars/page.tsx` (load function, ~:58)
- Modify: `claoj-web/src/app/[locale]/admin/AdminShell.tsx:298`
- Test: `claoj-web/__tests__/app/adminLicensesStaleSearch.test.tsx`; update `claoj-web/__tests__/components/AdminShell.test.tsx:76-86`

**Stale guard:** use the existing `useLatestRequest` (`@/hooks/useLatestRequest`), the same way as `admin/languages/page.tsx:54`. Call `const isLatest = beginRequest()` before the request. After `await`, return without touching state if `!isLatest()`. That covers rows, total, the error toast, and `setLoading(false)`.

**Cap:** `<main>` already has `container` (max 1536px), and the admin sidebar takes its share, so the content column is never wider than 1400px and the cap does nothing. Change the wrapper class to `mx-auto w-full p-4 lg:p-8`. Rename the AdminShell test to `it('centres the content column without a width cap')`: keep the `mx-auto` and `w-full` asserts, and assert `className` does **not** contain `max-w-`.

- [ ] **Step 1: Write failing tests**

`adminLicensesStaleSearch.test.tsx`: `adminLicenseApi.list` returns two deferred promises in order. The first call (search `a`) resolves **after** the second (search `ab`). Expect the rows shown to be those for `ab`. Use jest fake timers for the 300 ms debounce, or mock `useDebounce` to return its input.
Update the AdminShell test as above.

- [ ] **Step 2:** Run both → FAIL.
- [ ] **Step 3:** Implement the guard in both pages and the class change.
- [ ] **Step 4:** Run both tests, `npx tsc --noEmit`, and eslint on the changed files → PASS.
- [ ] **Step 5:** Commit `fix(web): guard licenses/nav-bars search against stale responses; drop inert admin width cap`.

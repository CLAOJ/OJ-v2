# Admin panel fixes, part 4 — plan

Source: `claoj-web/.ui-design/reviews/admin-live-20261212.md` (combined report) and the two detailed reports next to it: `admin-live-20261212-codex.md` (ids C D1–D6, B1–B19) and `admin-live-20261212-pi.md` (ids P F1–F29). Every task cites the ids; open the detailed report for exact file:line evidence. Line numbers in the reports are from `26bcdc0`; the hotfix only touched the test-case editor. Re-read the lines before editing.

Branch: `fix/admin-4` from `main`. One commit per task (fix rounds may add commits).

## Global Constraints
- Work in `F:/Coding/CLAOJ/OJ-v2`. Web in `claoj-web/`, Go API in `claoj/`. Never touch `OJ/` (v1).
- No DB schema changes. No new npm or Go dependencies.
- i18n: every new user-visible string gets a key in BOTH `claoj-web/src/i18n/en.json` and `vi.json` (they are parity-checked). Vietnamese must be real Vietnamese.
- Phone rules (below 640px): form controls 16px text; tap targets ≥ 40px (`min-h-10`/`min-w-10`, or a padded label row). Desktop (≥ sm) keeps today's sizes: use `max-sm:`/`sm:` pairs, never grow desktop controls.
- Theme tokens only (`bg-card`, `text-muted-foreground`, `text-warning`, …); no raw hex or raw palette.
- Confirmations use the existing `useConfirm()` from `@/components/providers/ConfirmProvider` (`await confirm(message, { variant: 'danger' })` returns boolean). Message names the target (judge name, username, problem code…).
- Each task adds or extends jest tests for the behaviour it changes (Go tests for Go changes). Follow the existing mock pattern in `claoj-web/__tests__/components/BurstFlagReview.test.tsx` / `ProblemDataTestCaseEditor.test.tsx` (real en.json through a next-intl mock).
- Gates per task: `npx tsc --noEmit -p .` clean; `npx eslint <changed files>` no new errors and no new warnings; `npx jest` all pass (baseline 591). Go: `go vet ./...` and `go test ./...` in `claoj/`.
- Do not change behaviour outside the listed findings. Do not reformat files.

---

## Task 1 — Shared dialog and focus-trap fixes (C D1, D2, D3, D6, H1; P F24)
Files: `claoj-web/src/components/ui/Dialog.tsx`, `claoj-web/src/hooks/useFocusTrap.ts`, `claoj-web/src/components/ui/ConfirmDialog.tsx`, `claoj-web/src/components/admin/EntityPicker.tsx`, tests in `__tests__/components/Dialog.test.tsx`, `ConfirmDialog.test.tsx`, `EntityPicker.test.tsx`.

1. **Names (D1).** `DialogTitle` and `DialogDescription`: `const autoId = React.useId(); const effective = id ?? autoId;` render `id={effective}` and register `effective` with the context (clear it on unmount). Every dialog using `DialogTitle` then gets `aria-labelledby`.
2. **Focusable set (D2).** In `useFocusTrap`, filter the candidates to enabled and visible elements: not `:disabled`, not inside a disabled `fieldset`, not `[hidden]`/`aria-hidden="true"` ancestors, `getClientRects().length > 0` (jsdom: also accept elements when layout is unavailable — keep tests working by treating `offsetParent === null` as hidden only when `getClientRects` exists and returns 0 AND the element is not the active element). Use the filtered list for initial focus and for the Tab wrap. If the list is empty, focus the container (`tabIndex=-1` on it) and `preventDefault` every Tab.
3. **Restore (D3).** Capture the opener synchronously when the trap activates, before any focus moves: use `useLayoutEffect` for the capture. Restore focus in the cleanup of the active effect as well (covers unmount while active), only if the opener is still connected (`isConnected`). Remove `autoFocus` from the ConfirmDialog phrase input and mark it `data-dialog-initial-focus` instead (Cancel keeps `data-dialog-initial-focus` when there is no phrase, as today).
4. **Topmost only (D6).** Module-level stack of active trap ids in `useFocusTrap`; push on activate, remove on cleanup. Escape and Tab handling act only when this trap is the top of the stack. `EntityPicker`: when its popup consumes Escape, `e.stopPropagation()` (and `preventDefault`) so the parent dialog stays open.
5. **`DialogTrigger asChild` (H1).** Return `React.cloneElement(child, { onClick: (e) => { child.props.onClick?.(e); if (!e.defaultPrevented) onOpenChange?.(true); } })` for a single valid element child.
6. **Untranslated defaults (P F24, C B19 shared part).** `Dialog.tsx` close button default label → `useTranslations('Common')` key (add `Common.closeDialog` if missing). `ConfirmDialog` default `confirmText`/`cancelText` → translated `Common` keys. Delete the unused `DeleteConfirmDialog` export (grep first; it must have no importers).

Tests: title auto-id gives the dialog an accessible name; a dialog whose last button is disabled keeps Tab inside (Tab from the last enabled control goes to the first); Shift+Tab from first goes to last enabled; closing by unmounting returns focus to the opener; two stacked dialogs — Escape closes only the top one; EntityPicker Escape inside a Dialog leaves the dialog open; `DialogTrigger asChild` opens the dialog on click and still calls the child's own onClick.

## Task 2 — Confirm destructive one-tap actions (H2–H5, P F18)
Files: `claoj-web/src/app/[locale]/admin/judges/page.tsx`, `admin/judges/[id]/page.tsx`, `admin/problems/[code]/data/page.tsx`, `src/components/admin/UserEditorModal.tsx`, `admin/contests/[key]/participations/page.tsx`, `admin/submissions/page.tsx`, i18n, tests.

- Judges list and detail: Block and Disable go through `confirm(t('judges.confirmBlock'|'judges.confirmDisable', { name }), { variant: 'danger' })`. Enable/Unblock stay one tap.
- Batch upload (data page `handleBatchUpload`): when `subtaskPoints` is empty (replace-all mode), confirm first with problem code and current test-case count (`problemData.test_cases.length`); on cancel reset the file input and do nothing.
- UserEditorModal security rows: disabling TOTP or WebAuthn confirms with the username and factor.
- Participations: disqualify and un-disqualify confirm with the participant's username.
- Submissions: Rescore confirms like Rejudge does.
Tests: for each, cancelling the confirm sends no request; accepting sends exactly one.

## Task 3 — Search boxes that do nothing (H6, C B6–B7, P F2)
Files: Go `claoj/api/v2/admin_language.go`, `admin_license.go`, `admin_navigation_bar.go` (+ tests), web `src/lib/adminApi.ts`, `admin/languages/page.tsx`, `admin/licenses/page.tsx`, `admin/navigation-bars/page.tsx`, `admin/tickets/page.tsx`, `admin/tickets/[id]/page.tsx`, tests.

- Go: each of the three list handlers accepts `search` (trimmed; empty = no filter) and filters with `LIKE %term%` on the obvious text columns (languages: `key`, `name`; licenses: `key`, `name`; navigation bars: `key`, `label`), escaping `%` and `_`. Total count reflects the filter. Go test per handler: search narrows the list and the total.
- Web: the three `list()` calls take `search`; pages debounce the box (existing `useDebounce` hook if present, else 300 ms), include the term in the fetch deps, and reset to page 1 on change.
- Tickets list: pass the search term to the API (`adminApi.ts` ticket list already supports `search`), reset page 1.
- Ticket assignment (tickets/[id]): pass `userSearch` to the user search call; seed `selectedAssignees` with the ticket's current assignees when the picker opens. If `EntityPicker` fits (multi user picker with server search), use it; otherwise fix the existing picker in place.
Tests: typing in each search box calls the API with the term and page 1; assignment opens with current assignees checked.

## Task 4 — Bugs that lose or misroute work (C B8, B9, B13, B14, B15, B17; P F10)
- B9: `admin/misc-configs/page.tsx` and `admin/languages/page.tsx` — "Add" clears the edit target; closing and successful save clear it too.
- B13: `admin/tickets/[id]/page.tsx` — stop writing fetched notes into the editable state inside `queryFn`. Seed the notes draft once per ticket id (effect keyed by ticket id) and after a successful notes save; refetches must not overwrite a dirty draft.
- B14: `src/components/contests/ClarificationList.tsx` — keep answer drafts and the public flag per clarification id (a `Record<id, {text, isPublic}>`, or a keyed child form).
- B15: `admin/problems/[code]/editorial/page.tsx` — do not show the form until the lookup (and detail, when one exists) succeeded; on error show an error with Retry. Clearing publish/expiry dates sends an explicit `null` (check the Go handler accepts null; if it ignores it, add clearing support there with a Go test).
- B8: `admin/language-limits/page.tsx` — an unresolved problem code must not silently become "all problems": resolve the code with a direct lookup; changing the problem filter resets page 1.
- B17/F10: `comments`, `blog-posts`, `taxonomy`, `misc-configs`, `redirects`, `language-limits` — filter changes reset page to 1; remove calls that fetch with the old page right after `setPage(1)`; ignore stale responses (request counter or AbortController) where the page fetches in an effect.
Tests: one per bullet (draft survives a refetch; drafts per clarification; Add after Edit creates; filter change requests page 1; editorial error shows no form).

## Task 5 — Move the five hand-rolled modals onto ui/Dialog (C D4, D5; P F27)
Files: `admin/contests/tags/page.tsx`, `src/components/admin/OrganizationEditModal.tsx`, `admin/submissions/page.tsx` (batch rejudge), `admin/problems/[code]/data/page.tsx` (test-case content editor — keep the hotfix behaviour: draft, Save disabled until edit, read-only truncated note), `admin/tickets/[id]/page.tsx` (assignment), `src/components/admin/UserEditorModal.tsx` (loading/error states keep a header with a close button; error state adds Retry).
Use `Dialog`, `DialogContent`, `DialogHeader`, `DialogTitle`, `DialogFooter` like `CloneProblemModal.tsx`. Keep every existing field, handler and test id. Tests: each modal has role dialog with a name, closes on Escape, and the existing behaviour tests still pass.

## Task 6 — Error, loading and saving states (C B10, B11, B12; P F11)
- New `src/components/ui/ErrorState.tsx`: message + Retry button (`onRetry`), translated defaults. Use it on: `groups` (replace the `groupsError ? null` blank), problem/contest editor detail failure, burst-flag detail, name-styles, organizations, classes, organization-requests, burst-flags list, participations, and the judge/submission/ticket detail pages (distinguish 404 "not found" from other errors).
- Mutations listed in C B11 get `onError: (e) => toast.error(adminErrorMessage(e, t('...Failed')))`.
- Save/Delete buttons in the CRUD dialogs listed in C B12 are disabled while their request runs (track pending per handler).
- Deleting the last row of the last page moves to the previous page (C B18) on `languages`, `licenses`, `redirects`.
Tests: a failed list query shows the error with Retry and Retry refetches; a double click on Save sends one request.

## Task 7 — Phone tap targets and labels (P F5–F8, F28; C dialog sizing table)
- `admin/AdminShell.tsx` breadcrumb links: `inline-flex items-center min-h-10 sm:min-h-0`.
- `ui/Table.tsx` cells: phone padding `max-sm:py-3`; row main links get `inline-flex min-h-10 items-center sm:min-h-0`.
- `ui/Switch.tsx`: ≥ 40px hit area on phones without changing the visual track (padding/pseudo-element on the root).
- `EntityPicker` chip remove: `max-sm:p-2` (≥ 40px hit area with negative margin so chips do not grow).
- Checkboxes: wrap in labels with `min-h-10 sm:min-h-0 items-center` rows — `comments`, `submissions`, `name-styles`, `problems/[code]/diff`, `JudgeRoutingFields`, `CloneProblemModal` option rows, groups permission rows, achievements checkboxes.
- `CloneProblemModal` footer buttons: `min-h-10` (not `h-10 flex-1` in the column footer).
- `UserEditorModal` tabs: `min-h-10`.
- Leftover `p-2` row icon buttons (organizations, contests/tags, …): same class string as the merged 40px admin row buttons.
- `plagiarism` buttons: `ui/Button size="sm"`.
- Labels: every admin list search input gets an `sr-only` label (or `aria-label`) with its placeholder text; translation and announcement form fields get `id` + `htmlFor`; icon-only buttons/links (back arrows, flat-pages / language-limits / misc-configs row buttons, judge detail, achievements toggles) get `aria-label`s.
Tests: extend existing component tests for Switch/EntityPicker/AdminShell to assert the classes or labels; add one test that the translations form fields are labelled.

## Task 8 — Translations and dates (P F13, F14, F19, F20; C B19)
- `admin/problems/[code]/clarifications/page.tsx`: replace the three `alert()` calls with translated `toast.error`, confirm delete with `useConfirm`, and format the relative time with the app's dayjs helper (`src/lib/date.ts`) instead of date-fns.
- `src/components/admin/ProblemForm.tsx` submit button text → i18n keys.
- `admin/problems/[code]/editorial/page.tsx` language option labels → i18n.
- Raw enums: burst-flag verdict, diff result/status → existing `Submissions.status.*` keys; plagiarism `origin` → new keys.
Tests: clarifications page shows a Vietnamese relative time with the vi messages; delete asks for confirmation.

## Task 9 — Desktop layout (P F15, F16, F21, F22, F23, F26)
- `AdminShell.tsx`: content wrapper `mx-auto w-full max-w-[1400px]`; inner `<main>` → `<div>` (one main landmark); sidebar `sticky` offset accounts for the layout's top padding so it does not jump.
- `admin/submissions/page.tsx` filter grid: `lg:grid-cols-3 xl:grid-cols-5`.
- Sticky action cells (`problems`, `contests`, `users`, `submissions`): same background as their row/header and keep hover.
- `burst-flags/[id]` source `<pre>`: `whitespace-pre-wrap break-all`.
Tests: AdminShell renders exactly one `main` landmark (the layout's); other items are class changes covered by review.

---

## Out of scope (noted, not done)
- Cloudflare hidden-link injection (P F1): edge setting, not repo.
- Server-rendering the admin shell (P F17), table/header unification (P F25), pagination unification (P F12), `adminErrorMessage` server-text policy (P F20), achievements validation details (C B16) beyond what Task 4 touches.

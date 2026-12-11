# Web mobile UX, part 2 — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Finish the items left open by part 1 (`2026-12-12-web-mobile-ux.md`): a working "Delete account" (self-deactivate + anonymize), dead `bg-primary-*` classes, hand-rolled inputs still at 14px / under touch size, raw palette colours instead of theme tokens, and page reflows on phones (problem page, problems list, home, profile, settings).

**Spec:** `claoj-web/.ui-design/reviews/mobile-20261211.md` plus the detailed lists in `claoj-web/.ui-design/reviews/mobile-20261211-public-pi.md` and `mobile-20261211-admin-codex.md`. Account deletion semantics were decided by the owner: **self-deactivate + anonymize, keep submissions and rankings**.

**Tech Stack:** Go 1.25 + Gin + GORM (`claoj/`), Next.js 16 + React 19 + Tailwind v4 + next-intl + jest (`claoj-web/`).

## Global Constraints

- Same UI rules as part 1: mobile-first, desktop (≥640px, or ≥1024px for `lg:` layout changes) must look as today unless a task says otherwise; form controls 16px on phones (`text-base sm:text-sm`); touch targets ≥40px on phones; theme tokens only, no raw hex / `bg-white`.
- Shared components already mobile-sized in part 1: `ui/Button` (`h-11 sm:h-9`, `sm: h-10 sm:h-8`, `icon: h-11 w-11 sm:h-9 sm:w-9`), `ui/Input`/`ui/Select` (`h-11 sm:h-9|sm:h-10`, `text-base sm:text-sm`), `ui/Textarea`, `ui/Dialog`, `ui/ConfirmDialog`. Callers passing a bare `h-*`/`text-sm` through `cn()` only override the mobile value — pass `sm:` variants instead.
- All user-visible strings go through next-intl; add every new key to both `src/i18n/en.json` and `src/i18n/vi.json`.
- Database: v1 Django schema, table names `auth_user`, `judge_profile`, … Never AutoMigrate a Django model. No schema changes in this plan.
- Verification per task. Web (in `claoj-web/`): `npx tsc --noEmit`, `npm run lint` (baseline 0 errors / 163 warnings — must not add errors), `npx jest` (baseline 559 passing). Go (in `claoj/`): `go build ./... && go vet ./... && go test ./...`.
- One commit per task, conventional message (`feat(...)`/`fix(...)`).

---

### Task 1: Backend — self-service account deactivation (Go)

**Files:** new handler in `claoj/api/v2/auth/` (e.g. `account_delete.go` + `_test.go`), route in `claoj/api/router.go` next to `protected.POST("/auth/password/change", …)` (line ~554).

- [ ] `POST /api/v2/auth/account/delete` on the `protected` group. Body `{ "password": string, "confirm": string }`.
  - `confirm` must equal the user's current username exactly, else 400.
  - If the user has a usable password (`auth.CheckPassword` works on it), `password` is required and must be correct, else 401 `"current password is incorrect"`. Users without a usable password (OAuth-only) skip the password check but still need `confirm`.
  - Superusers and staff: refuse with 403 (they must be demoted by another admin first) — prevents locking the site out.
- [ ] In ONE DB transaction:
  - `auth_user`: `is_active=false`, `username="deleted_<user id>"`, `email=""`, `first_name=""`, `last_name=""`, `password` = an unusable value (Django convention: `"!"` + 40 random chars).
  - `judge_profile`: `about=NULL`, `notes=NULL`, `api_token=NULL`, `is_totp_enabled=false`, `totp_key=NULL`, `scratch_codes=NULL`, `is_webauthn_enabled=false`, `username_display_override=""`, `user_script=""`, `ip=NULL`, `is_unlisted=true`.
  - Delete the user's rows in the WebAuthn credential table and the social-auth link table (find the models/table names in `claoj/models`; skip a table that does not exist in models and note it in the report).
  - Keep submissions, contest participations, ratings, comments, organization memberships (rankings stay intact).
- [ ] After commit: `RefreshStore.RevokeAllForUser(userID)` (as `PasswordChange` does), `cookie.Helper().ClearAuthTokens(c)`, write an audit-log entry if the `auditlog` package has a helper for user actions, return 200 `{ "message": "account deleted" }`.
- [ ] Verify (test) that login with the old username/password now fails and that `is_active=false` users are refused by the login path (if login already gates on `is_active`, just assert it).
- [ ] Tests (sqlite, existing test helpers in `api/v2`): wrong confirm → 400; wrong password → 401; staff/superuser → 403; success → fields scrubbed, `is_active=false`, other users untouched, submissions still present.
- [ ] Verify `go build ./... && go vet ./... && go test ./...` and commit `feat(auth): let users deactivate and anonymize their own account`.

### Task 2: Frontend — wire "Delete account"

**Files:** `claoj-web/src/components/settings/account/DangerZone.tsx`, its test, i18n files.

- [ ] Button opens a `ui/Dialog` with: warning text (existing `deleteAccountWarning`), a "type your username to confirm" `ui/Input` (`autoComplete="off"`), a password `ui/Input` (`type="password" autoComplete="current-password"`; hide it for users without a password only if the auth context exposes that — otherwise always show it and let the API decide), Cancel + destructive Confirm buttons. Confirm is disabled until the typed username matches.
- [ ] POST `/api/v2/auth/account/delete` using the app's existing API client (same one PasswordChangeForm uses). On 200: clear client auth state the same way logout does, `toast.success`, redirect to `/`. On error: show the API error inline in the dialog (not `alert()`).
- [ ] Tests: confirm disabled until username matches; success calls the endpoint with `{password, confirm}` and triggers logout/redirect; error renders inline.
- [ ] Verify and commit `feat(web): delete account from settings`.

### Task 3: Remove dead `bg-primary-*` classes

**Files:** every `src/**/*.tsx` using `bg-primary-10`, `border-primary-50` or any other `*-primary-<number>` class; `src/app/[locale]/globals.css`.

- [ ] These classes compile to nothing today (the `--color-primary-*` vars live in `@layer base` as bare HSL triplets, not in `@theme`). Remove the dead classes so the rendered result is **unchanged**. Do NOT register them in `@theme` (`primary-10` is the dark navbar slate; activating it would paint dark panels in light mode).
- [ ] If after removal nothing references a `--color-primary-<n>` variable (grep CSS and TSX, including `var(--color-primary-…)`), delete those unused declarations from globals.css; otherwise keep them.
- [ ] Verify (`npx next build` must also succeed) and commit `fix(web): drop primary-scale classes that never rendered`.

### Task 4: Hand-rolled inputs → shared controls

**Files:** every hand-rolled `<input>`/`<select>`/`<textarea>` with its own `text-sm`/`h-8`/`h-9` class string in `src/app/[locale]/**` and `src/components/**`. Known sites (from the reviews): problems filters (`ProblemsPageContent.tsx` ~226/258/306), `ContestsPageContent.tsx` ~281, `users/page.tsx` ~140, `submissions/page.tsx` ~196/246/260/272, `MarkdownEditor.tsx` ~181, `CommentDialogs.tsx` ~101, `TagSelect.tsx` ~59, `login/page.tsx` ~268, `register/page.tsx` ~142, `PasswordChangeForm.tsx` ~75, `organization/[id]/manage/page.tsx` ~472, `organization/[id]/page.tsx` ~361, admin `plagiarism`, `judges/[id]`, `contests` and any other admin page with `h-8`/`h-9` raw inputs.

- [ ] Prefer swapping to `ui/Input`/`ui/Select`/`ui/Textarea` when the element is a plain text/number/search/select/textarea control and the swap keeps desktop looks; otherwise keep the element and change its classes to the mobile-first pattern (`h-11 sm:h-9` or the original desktop height, `text-base sm:text-sm`).
- [ ] Do not touch checkboxes, radios, range or file inputs (except file inputs' text size if trivially).
- [ ] While there, add missing `id`/`htmlFor` label links and `autoComplete` on login/register/password fields (`username`, `current-password`, `new-password`, `email`).
- [ ] Verify and commit `fix(web): 16px, touch-sized inputs everywhere`.

### Task 5: Design-token sweep

**Files:** `src/components/ui/Alert.tsx`, `Badge.tsx`, `Button.tsx` variants, `globals.css`, then the call sites with raw palette colours.

- [ ] Check which semantic tokens exist in globals.css `@theme inline` (`--color-success`, `--color-warning`, `--color-destructive`, `--color-primary-foreground`, `--color-muted-foreground`, …). Add `--color-code-bg` (light and dark values matching today's `#1e1e1e` editor chrome) if missing.
- [ ] Alert/Badge/Button success/warning/info variants: use the tokens instead of `emerald-*`/`amber-*`/`blue-*`.
- [ ] Sweep `src/**` for: `text-white` on `bg-primary` → `text-primary-foreground`; `bg-white` → `bg-card`; `bg-[#1e1e1e]` → `bg-code-bg`; `text-red-*`→`text-destructive`; `text-emerald-*/green-*` (status meaning) → `text-success`; `text-amber-*/yellow-*` (warning meaning) → `text-warning`; `text-gray-*` → `text-muted-foreground`. **Leave alone:** rating colours, verdict colours (AC/WA/TLE…), syntax-highlight themes, print CSS, chart series colours, and anything whose colour is data (not semantics). If unsure, leave it and list it in the report.
- [ ] Verify (also `npx next build`) and commit `refactor(web): use theme tokens instead of raw palette colours`.

### Task 6: Reflow — problem page and problems list (phones)

**Files:** `src/app/[locale]/problem/[code]/ProblemPageContent.tsx`, `src/app/[locale]/problems/ProblemsPageContent.tsx`.

- [ ] Problem page `<lg`: add a compact limits row (time limit, memory limit, file I/O if any) right under the statement title; add a sticky bottom bar `fixed inset-x-0 bottom-0 z-30 border-t bg-card p-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] lg:hidden` with a Submit button that scrolls to / focuses the editor (or submits if the existing submit handler can be called directly — reuse it, do not duplicate logic); add bottom padding to the page on `<lg` so the bar never covers content.
- [ ] Problems list `<lg`: the problem table comes before the sidebar (streak, trending, random) using `order-*` classes; the filter panel is collapsed into a `<details>` (summary = "Filters" + active-count) unless filters are non-default (`isDefaultView` exists); on `≥lg` it renders exactly as today.
- [ ] Problems table: hide the code column on phones (`hidden sm:table-cell`) so titles have room; make each row's title link stretch over the row (`after:absolute after:inset-0` with `relative` row) only if it does not break other links in the row.
- [ ] Verify and commit `fix(web): problem page submit bar and problems list order on phones`.

### Task 7: Reflow — home, profile, settings (phones)

**Files:** `src/app/[locale]/HomePageContent.tsx`, `src/app/[locale]/user/[username]/UserProfilePageContent.tsx`, `src/app/[locale]/settings/page.tsx`.

- [ ] Home `<lg`: Ongoing Contests block appears above the blog feed (reuse the same component; render it in a `lg:hidden` slot above the feed and keep the sidebar copy `hidden lg:block`, or use `order-*` if the DOM allows); leaderboard widgets stay in the sidebar after the feed.
- [ ] Profile `<lg`: show the identity header (avatar, name, rating, key stats) first, then the tab bar and tab content, then the rest of the sidebar details; tab strip gets `flex-wrap sm:flex-nowrap` or visible scroll cue so all tabs are discoverable; PP breakdown `grid-cols-3` → `grid-cols-1 sm:grid-cols-3`; rating chart `h-[240px] sm:h-[400px]`.
- [ ] Settings `<md`: the 7 vertical tab buttons become a horizontal scrolling strip (`flex md:block overflow-x-auto no-scrollbar -mx-4 px-4 md:mx-0 md:px-0`, items `shrink-0`), and the content pane padding `p-4 sm:p-8`.
- [ ] Verify and commit `fix(web): home, profile and settings layout on phones`.

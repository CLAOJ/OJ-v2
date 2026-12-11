# Web mobile UX fixes — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Fix the highest-impact phone problems found in the 2026-12-11 mobile review: iOS zoom on inputs, undersized touch targets, broken/unsized dialogs, cramped pagination, hover-only actions, clipped tables, and a few real bugs.

**Spec:** `claoj-web/.ui-design/reviews/mobile-20261211.md` (sections "Fix these first", "Critical", "Real bugs"). Detailed per-file findings: `claoj-web/.ui-design/reviews/mobile-20261211-public-pi.md` and `mobile-20261211-admin-codex.md`.

**Tech Stack:** Next.js 16, React 19, Tailwind v4, jest + Testing Library. All work is in `claoj-web/`.

## Global Constraints

- Mobile-first with desktop unchanged: every size change uses the pattern `<mobile class> sm:<current desktop class>` so that at ≥640px the UI looks exactly as today.
- Form controls on mobile: font-size 16px (`text-base`), desktop keeps `text-sm`.
- Touch targets on mobile: ≥40px (`h-10`) for small buttons, 44px (`h-11`) for default/icon buttons.
- Use theme tokens (`bg-card`, `text-primary-foreground`, `bg-muted`, …), never raw hex or `bg-white`.
- No new dependencies. No new abstractions beyond what a task names.
- Verification for every task, run in `claoj-web/`: `npx tsc --noEmit`, `npm run lint`, `npx jest` — all must pass (fix or update tests that assert the old class strings).
- One commit per task, conventional message `fix(web): …`.

---

### Task 1: Shared form controls and Button touch sizes

**Files:** `src/components/ui/Input.tsx`, `src/components/ui/Select.tsx`, `src/components/ui/Textarea.tsx`, `src/components/ui/Button.tsx`, their tests under `__tests__/components/`.

- [ ] Input/Select: replace `h-9 … text-sm` with `h-11 sm:h-9 … text-base sm:text-sm` (keep `file:text-sm`). Textarea: `text-base sm:text-sm`.
- [ ] Button sizes: `default: "h-11 sm:h-9 px-4 py-2"`, `sm: "h-10 sm:h-8 rounded-md px-3"`, `lg: "h-11 sm:h-10 rounded-md px-5"`, `icon: "h-11 w-11 sm:h-9 sm:w-9"`.
- [ ] Update any tests asserting the old classes; add one assertion each that Input has `text-base` and Button icon has `h-11`.
- [ ] Verify and commit `fix(web): mobile-size form controls and buttons`.

### Task 2: Dialog fixes

**Files:** `src/components/ui/Dialog.tsx`, `src/components/ui/ConfirmDialog.tsx`, `__tests__/components/Dialog.test.tsx`.

- [ ] Bug: line ~56 `.split(/s+/)` → `.split(/\s+/)` and `/^(w+:)?max-w-/` → `/^(\w+:)?max-w-/`. Add a test: a `DialogContent` with `className="sm:max-w-md p-4"` puts `sm:max-w-md` on the panel and does not put `p-4` there.
- [ ] Panel height: replace `max-h-[90vh]` with `max-h-[calc(100dvh-2rem)]`; panel keeps `overflow-y-auto`.
- [ ] `DialogClose` (≈line 143): size `h-10 w-10 inline-flex items-center justify-center`.
- [ ] ConfirmDialog: render a `DialogClose` (with an aria-label from existing translations, e.g. common "close"/"cancel" key already present) at `absolute right-2 top-2`; make its panel `relative`.
- [ ] Dialog footer (≈line 161): `flex flex-col-reverse gap-2 sm:flex-row sm:justify-end` (keep existing desktop look).
- [ ] Verify and commit `fix(web): dialog width parsing, dvh height, close button`.

### Task 3: PaginationBar on phones

**Files:** `src/components/ui/PaginationBar.tsx`, its test if any.

- [ ] Container padding `px-6` → `px-3 sm:px-6`.
- [ ] Page-number window: 3 numbers below `sm`, 5 at `sm`+. Simplest: keep computing 5, and give the outer two numbers `hidden sm:flex` (or equivalent) so 7 buttons become 5 on phones (5×40 + 4×8 = 232px).
- [ ] 11px text (`text-[11px]`) in the page-size buttons and range summary → `text-xs`.
- [ ] Verify and commit `fix(web): fit pagination bar on phones`.

### Task 4: Hover-only actions and clipped tables

**Files:**
- Hover-only: `src/components/comments/CommentActions.tsx:34`, `src/components/ui/MathRenderer.tsx:61`, `src/app/[locale]/notifications/page.tsx:~234`, `src/components/blog/BlogPostCard.tsx:~61`.
- Clipped tables: `src/app/[locale]/admin/contests/[key]/participations/page.tsx:98`, `src/app/[locale]/admin/navigation-bars/page.tsx:209`, `src/app/[locale]/admin/misc-configs/page.tsx:165`, `src/app/[locale]/admin/plagiarism/page.tsx:~285`, `src/app/[locale]/contest/[key]/ContestPageContent.tsx:495`, `src/components/submission/TestCaseResults.tsx:181-210`.

- [ ] Each `opacity-0 group-hover:opacity-100` reveal → `opacity-100 md:opacity-0 md:group-hover:opacity-100 focus-visible:opacity-100` (add `md:group-focus-within:opacity-100` where the group contains focusable children). CommentActions ⋮ button also gets `aria-label` (use an existing translation key if one exists, else add `moreActions` to both `vi` and `en` message files).
- [ ] Each table wrapper `overflow-hidden` → `overflow-x-auto` (keep rounded border). Plagiarism table: wrap in `max-w-full overflow-x-auto`.
- [ ] TestCaseResults: wrap the header grid and the rows in one `overflow-x-auto` div and give both grids `min-w-[560px] sm:min-w-0`; the outer card keeps `overflow-hidden` only if it no longer clips (move clipping to the scroll div).
- [ ] Verify and commit `fix(web): show touch actions and scroll clipped tables on phones`.

### Task 5: Real bugs

**Files:** `src/components/settings/webauthn/CredentialList.tsx`, `src/components/settings/account/TwoFactorSection.tsx`, `src/app/[locale]/globals.css`, `src/app/[locale]/forgot-password/page.tsx`, `reset-password/page.tsx`, `resend-verification/page.tsx`, `verify-email/page.tsx`.

- [ ] CredentialList ≈line 157-163: remove the standalone "Delete credential" button that calls `setDeletingId(credentials?.[0]?.id ?? null)`; per-item delete (≈line 65) stays. Adjust tests.
- [ ] TwoFactorSection ≈line 233: backup-code container `bg-white` → `bg-card`.
- [ ] globals.css: define the two utilities used across the app but defined nowhere: `no-scrollbar` (hide scrollbar: `scrollbar-width:none` + `::-webkit-scrollbar{display:none}`) and `custom-scrollbar` (thin: `scrollbar-width:thin`). Use Tailwind v4 `@utility` blocks.
- [ ] The four auth pages import `Link` from `next/link`: switch to the locale-aware `Link` from `@/navigation` (check `src/navigation.ts` exports it) so `/login` keeps the locale prefix.
- [ ] Verify and commit `fix(web): stray passkey delete, dark backup codes, scrollbar utilities, locale links`.

## Out of scope (rulings)
- "Delete account" button with no handler: needs a backend flow; not wired here.
- `bg-primary-10`-style classes that compile to nothing: fixing changes visuals on ~10 sites; separate change.
- Page reflows (problem submit bar, list/profile ordering, settings tabs) and the token sweep: later plan.

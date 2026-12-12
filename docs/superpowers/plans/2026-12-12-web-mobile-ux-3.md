# Web mobile UX, part 3 — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Fix the top items of the 12-12 mobile re-review, made after merging the remote UI work: prose overflow, the new phone code editor, AdminShell offsets and drawer, the shared dialog, problem page and submissions targets, a small-target sweep, admin editor grids, and three page-level overflows.

**Spec:** `claoj-web/.ui-design/reviews/mobile-20261212.md` (top-fixes table). Details and file:line evidence are in `mobile-20261212-public-pi.md` (N-numbers) and `mobile-20261212-admin-codex.md` (numbered findings, N1–N3).

**Tech Stack:** Next.js 16 + React 19 + Tailwind v4 + next-intl + jest (`claoj-web/`).

**Out of scope (own plan later):**
- `ui/Table.tsx` mobile variant and the contest scoreboard / rank sticky-column rework (about 15 tables).
- The five custom admin modals (organization, tag, batch rejudge, test-case, assignment).
- PhoneCodeEditor caret auto-scroll (pi N4) and the keyboard-inset editor height (N6). Both need a real phone to verify.

## Global Constraints

- Mobile-first. Desktop (≥640px, or ≥1024px for `lg:` layout changes) must look exactly as today unless a task says otherwise. Form controls must be 16px on phones (`text-base sm:text-sm`). Touch targets must be ≥40px on phones. Use theme tokens only (`text-success`, `text-warning`, `bg-code-bg`, …); raw palette is allowed only for data colours, syntax themes and print CSS.
- Shared components that are already mobile-sized: `ui/Button` (`h-11 sm:h-9`, `sm: h-10 sm:h-8`, `icon: h-11 w-11 sm:h-9 sm:w-9`), `ui/Input`, `ui/Select`, `ui/Textarea`, the `ui/Dialog` footer. `cn()` uses tailwind-merge, so a caller's bare `h-*`/`text-sm` overrides only the mobile value. Pass `sm:` variants instead.
- All user-visible strings go through next-intl. Add every new key to both `src/i18n/en.json` and `src/i18n/vi.json`.
- Every finding below came from a source review. Before editing, confirm it in the current code. If a finding is false or already fixed, skip it and say so in the report.
- Verification per task, in `claoj-web/`: `npx tsc --noEmit`, `npm run lint`, `npx jest`. Lint must add no errors and keep 162 warnings or fewer; jest must stay at 584 passing or more (the baseline after merge 48c97f2).
- One commit per task, with a conventional message.

---

### Task 1: Prose overflow + home countdown contrast

**Files:** `src/app/[locale]/globals.css`, `src/app/[locale]/HomePageContent.tsx`.

- [ ] In globals.css add `.prose table, .prose .katex-display { display: block; max-width: 100%; overflow-x: auto; }`. Check that the print rules (`.problem-print`) still render tables in full. If the new rule clips them, reset it inside `@media print`.
- [ ] `HomePageContent.tsx:654`: the countdown highlight `text-yellow-400` → `text-warning`.
- [ ] Verify and commit `fix(web): scroll wide prose tables and math; readable countdown`.

### Task 2: PhoneCodeEditor sizing

**Files:** `src/components/ui/PhoneCodeEditor.tsx` (and its test, if one exists).

- [ ] The text style object (`:30-33`): 16px font with a 24px line height below `sm`, and today's 14px/21px from `sm` up. The textarea, the highlight layer and the line-number gutter must all use the same metrics so the caret, the highlighting and the line numbers stay aligned. Where line height is used in JS (scroll or line maths), derive it from the same constant.
- [ ] Toolbar keys (`:165`): `h-10 min-w-10 sm:h-9 sm:min-w-9`. Toolbar gap: `gap-1 sm:gap-0.5`. Add a right-edge fade or similar visible cue that the key row scrolls.
- [ ] Editor chrome `bg-[#1e1e1e]` / `bg-white` (`:172`, `:179`) → `bg-code-bg`. The token is defined in globals.css (`--code-bg`); check what it holds in light and dark mode. If the light-mode editor must stay white, keep the light value and use the token only for the dark surface. Report what you did. Syntax-theme colours stay as they are.
- [ ] Verify and commit `fix(web): 16px text and 40px keys in the phone code editor`.

### Task 3: AdminShell offsets and drawer

**Files:** `src/app/[locale]/admin/AdminShell.tsx`.

- [ ] The navbar is `h-14 lg:h-16` (`Navbar.tsx:68`). The mobile drawer (`:243`) and the mobile sticky section bar (`:251`) use `top-16`; change both to `top-14`. The desktop sidebar (`:230`, `top-16`, `calc(100vh-4rem)`) stays unchanged.
- [ ] Drawer (`:237`): give it an accessible name (`aria-label` with an i18n key, or `aria-labelledby`). Close it on Escape. Lock body scroll while it is open. Move focus into it on open and restore focus to the toggle on close. A simple focus trap is enough; do not add a dependency.
- [ ] Drawer links (`:172`): at least 40px tall on phones (`min-h-10`, desktop unchanged). Toggle button (`:256`): at least 40px.
- [ ] Add a jest test: Escape closes the drawer and focus returns to the toggle.
- [ ] Verify and commit `fix(web): admin drawer offset, labelling and focus on phones`.

### Task 4: Shared Dialog + ConfirmDialog + clone modals

**Files:** `src/components/ui/Dialog.tsx`, `src/components/ui/ConfirmDialog.tsx`, `src/components/admin/CloneContestModal.tsx`, `src/components/admin/CloneProblemModal.tsx`, plus tests.

- [ ] `Dialog.tsx:86`: the panel becomes a bounded flex column (`max-h-[calc(100dvh-2rem)] flex flex-col`). The header and close control stay fixed while the body scrolls (`min-h-0 overflow-y-auto`). Phone padding `p-4 sm:p-6`. Do not change existing callers' desktop look. If a caller depends on the whole panel scrolling, keep that working; report any you had to adjust.
- [ ] `ConfirmDialog.tsx:99-110`: render the existing 44px close control from `Dialog.tsx` (around `:180`) in its header.
- [ ] Clone modals (`CloneContestModal.tsx:57`, `CloneProblemModal.tsx:59`): remove the nested fixed overlay and panel inside the Dialog. Render ordinary Dialog content, header, body and footer. Keep all behaviour and fields.
- [ ] Verify and commit `fix(web): dialogs scroll their body and always have a close button`.

### Task 5: Problem page targets and tab a11y

**Files:** `src/app/[locale]/problem/[code]/ProblemPageContent.tsx`.

- [ ] Phone tabs (statement / code / comments, about `:485-494`): `h-11` on phones. Give each tab `id` and `aria-controls`, and make the phone panels' `aria-labelledby` point at the phone tabs, not at the hidden desktop tabs (pi N8). Desktop tabs unchanged.
- [ ] Phone editor chrome (about `:864-869`, `:460-464`, `:926-931`): language select `h-11 text-base` on phones; Submit and Upload ≥40px on phones; wrap the row below `sm` if needed.
- [ ] Detail links and icon buttons (`:90-91`): `py-2.5 sm:py-1.5`, `size-10 sm:size-8`. The "reveal points" button (about `:545-556`): `min-h-10 px-2`.
- [ ] Verdict badge (about `:742-744`): raw `emerald-*`/`amber-*` → the same `success`/`warning` tokens the aside uses (`:512-513`).
- [ ] If the editor height at `:841` uses a fixed `calc(100dvh - X)` that depends on the tab height, retune it for the new tab height.
- [ ] Verify and commit `fix(web): touch-sized problem page tabs and editor chrome`.

### Task 6: Submissions list on phones

**Files:** `src/app/[locale]/submissions/page.tsx`.

- [ ] `:319`: move the `ResultChart` (`problemQuery && <ResultChart …/>`) out of the wrapper that gets `max-lg:hidden` when filters are closed, so phones always see it. The desktop layout (filters and chart side by side in `lg:grid-cols-[minmax(0,1fr)_14rem]`) must look the same as today.
- [ ] "Mine" and Filters toggles (`:248`, `:264`): `h-11 sm:h-9`. Give the Filters toggle a visible text label, as `ProblemsPageContent.tsx:281` does.
- [ ] Rows: make one link per row stretch over the row on phones (`max-lg:relative` row cell + `after:absolute after:inset-0` link), the same pattern as the problems table. Do this only if the other links in the row (user, problem) stay clickable above it (`relative z-10`). If not, skip it and report why.
- [ ] Verify and commit `fix(web): submissions chart, filter toggles and row targets on phones`.

### Task 7: Small-target sweep (public + admin)

**Files:** as listed.

- [ ] Home vote buttons (`HomePageContent.tsx` around `:257`): at least 40px.
- [ ] Contest cards (`ContestsPageContent.tsx:203-243`): Join, Enter, Details, virtual-join, the chevron and `RegisterButton` all ≥40px on phones (`min-h-10`, or `size="sm"` on ui/Button where that fits).
- [ ] Contest tab strip (`ContestPageContent.tsx:325`): tabs ≥40px tall plus a visible scroll cue (edge fade) on phones.
- [ ] Calendar month navigation buttons (`contests/calendar/page.tsx`): ≥40px.
- [ ] Problems filters (`ProblemsPageContent.tsx:433/:442/:447`): checkbox label rows `min-h-11`; range slider (`:465`) hit area ≥40px with the track still thin. Reset buttons there and in the problem sidebar: ≥40px on phones.
- [ ] Admin list row actions (`p-1.5` icon buttons, e.g. `admin/users/page.tsx:341`, `admin/problems/page.tsx:252`, `admin/contests/page.tsx:215`): `p-2.5 sm:p-1.5`, and an `aria-label` where one is missing.
- [ ] Desktop unchanged everywhere (`sm:` restores current sizes). Verify and commit `fix(web): 40px touch targets on remaining buttons`.

### Task 8: Admin editor grids

**Files:** the admin editors with an unconditional `grid-cols-2`/`grid-cols-3`: `OrganizationEditModal.tsx` (`:207/:246/:287`), `admin/languages/page.tsx` (`:191/:213/:234`), `admin/blog-posts/page.tsx:427`, `admin/classes/page.tsx:275`, `admin/comments/page.tsx`, `admin/flat-pages/page.tsx`, `admin/language-limits/page.tsx:351`, `admin/licenses/page.tsx:299`, `admin/navigation-bars/page.tsx`, and `problem-form/AuthorsSection.tsx:65`.

- [ ] `grid-cols-2` → `grid-cols-1 sm:grid-cols-2`, `grid-cols-3` → `grid-cols-1 sm:grid-cols-3`. For the language checkboxes in AuthorsSection keep two columns on phones, but add `min-w-0` and wrapping to the labels. Only change grids that hold form fields.
- [ ] Verify and commit `fix(web): admin editor fields stack on phones`.

### Task 9: Page-level overflow (from source review)

**Files:** `src/app/[locale]/organization/[id]/manage/page.tsx`, `src/components/settings/webauthn/RegistrationForm.tsx`, `src/app/[locale]/ticket/[id]/page.tsx`.

- [ ] Confirm each issue in code first; skip and report any that are false.
- [ ] Org manage tabs (`:172-205`): `overflow-x-auto no-scrollbar` on the row, `shrink-0` on the tabs, tabs ≥40px on phones.
- [ ] WebAuthn register button (`RegistrationForm.tsx:67-70`): `w-full sm:w-auto h-auto min-h-11 whitespace-normal`, so the long vi label wraps.
- [ ] Ticket bubbles (`:111-140`): `min-w-0` and `[overflow-wrap:anywhere]` on the message body; `p-4 sm:p-6` on the bubble and `p-4 sm:p-8` on the cards.
- [ ] Verify and commit `fix(web): stop sideways page scroll on org manage, passkeys and tickets`.

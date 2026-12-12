# Admin panel full review (live data + source), claoj-web, 2026-12-12

Review only: read files, do not edit source, do not run builds, never contact the live site. Working dir: F:/Coding/CLAOJ/OJ-v2/claoj-web (main = 26bcdc0, deployed).

Scope: the WHOLE admin panel, phone AND desktop, UI/UX AND behaviour: src/app/[locale]/admin/**, src/components/admin/**, and src/components/ui/* + src/hooks/* as admin uses them.

## Live measurements (taken today on claoj.edu.vn, logged in as admin, read-only)
- `.ui-design/reviews/admin-live-20261212/pages.json`: 90 page loads = 45 admin routes at 360px (key suffix `.m`, iPhone touch emulation) and 1440px (`.d`). Per page: pageOverflowX, smallTargets (<40px tall, or buttons <40px wide), inputsUnder16px, clippedNotInScroller, unnamedControls, unlabeledInputs, sidewaysScrollers, consoleErrors (incl. React #418 hydration mismatch), apiErrors.
- `.ui-design/reviews/admin-live-20261212/dialogs.json`: 100 attempts: on each page the script clicked up to 5 action buttons (create/add/edit/delete/clone/ban/...), then measured the dialog: role, name (aria-label / aria-labelledby), aria-modal, usesUiDialog (has `[data-dialog-body]` = the shared ui/Dialog), fitsViewport, focusInside + focused element on open, tabEscapes / shiftTabEscapes (25 Tab / Shift+Tab presses left the dialog), escCloses, focusReturnedTo (data-sweep index of the opener when focus returned, else a tag name), hasClose, small targets, inputs <16px, unlabeled fields, overlays (number of visible `.fixed.inset-0` layers). `noDialog: true` = the click opened nothing that has role=dialog (inline form, or a modal with no role).
- Known from the run: "Disable judge" on /admin/judges and /admin/judges/9 sends POST /api/admin/judge/<id>/disable immediately, no confirmation (the script blocked it).
- Caveats: "<40px" on desktop (1440) is expected by design (`h-11 sm:h-9`, `text-base sm:text-sm`); only flag desktop sizes if they hurt. Data-dependent pages were measured with real data (problem `helloworld`, contest `tonghophsg12tinh`, judge 9, burst flag 7, submission 193553, ticket 141).

## Context
- Earlier source-only admin review: `.ui-design/reviews/mobile-20261212-admin-codex.md`.
- Merged today (commits 7e5d9f9..1b32966 on main): AdminShell drawer top-14 / label / focus trap / Escape / 40px links; ui/Dialog scrolling body `[data-dialog-body]` + ConfirmDialog header/close + useFocusTrap `data-dialog-initial-focus`; clone modals on ui/Dialog; admin row icon buttons 40px on phones with aria-labels; admin editor grids `grid-cols-1 sm:grid-cols-2`; problem hard-delete with 409 when in use.
- Rules: phone = below 640px; controls 16px and targets >= 40px on phones; theme tokens only; every label linked; no page-level horizontal scroll; every dialog named, modal, focus-trapped, Escape-closable, focus returned to opener; destructive actions confirmed.

## Produce
1. For every automated flag that matters (group duplicates): CONFIRMED or FALSE POSITIVE, with the source file:line that causes it and why.
2. Findings the measurements cannot see, from the source: broken or missing behaviour, missing confirmations for destructive actions, error/loading/empty states, validation, pagination/filter bugs, i18n gaps (hardcoded English in vi), inconsistent patterns between admin pages, desktop layout problems.
3. Each finding: severity (High / Medium / Low), file:line, what the admin sees, the concrete fix. Prefer one edit in a shared component over many page edits.
4. A top-10 fix list, most impact first.
Verify every claim in the source; no generic advice.

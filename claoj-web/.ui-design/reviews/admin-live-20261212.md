# Admin panel full review — live (logged in) + source, 2026-12-12

Whole admin panel at 360px (touch) and 1440px, on prod `26bcdc0`, read-only (every non-GET request blocked by the harness).

**Method**
- Live sweep: 45 routes × 2 widths = 90 page loads. Up to 5 action buttons per page were clicked to open dialogs (100 attempts, 72 dialogs). Each dialog was measured, Tab-cycled, and closed with Escape.
- Measurements (`pages.json`, `dialogs.json`) and screenshots are kept locally, off the repo, because they show user data.
- Codex (`gpt-6.1-sol`) checked dialogs and behaviour: [admin-live-20261212-codex.md](admin-live-20261212-codex.md).
- pi (`litellm/auto`) checked pages, hydration, i18n and desktop: [admin-live-20261212-pi.md](admin-live-20261212-pi.md).
- Brief: [brief-20261212-admin-live.md](brief-20261212-admin-live.md).

✔ = checked by hand (source and/or live). C = Codex id, P = pi id.

## Clean
- No page scrolls sideways at either width, and no control is clipped.
- No API errors while the session was valid.
- Every detected dialog is `aria-modal`, fits the viewport and closes with Escape.
- The old nested clone overlays are gone, and the phone drawer and editor grids are fixed (12-12 work verified live).

## Fixed today (hotfix `467ec31`, merged to main, not pushed)
- ✔ **Test-case content editor** (`admin/problems/[code]/data`):
  - Typing snapped back, so editing was impossible, and Save sent only the last keystroke.
  - Files over the 256 KB preview limit are returned truncated. Typing once and saving wrote the cut copy back over the test file.
  - Fix: the textarea now holds the draft, Save is off until there is an edit, and truncated previews are read-only with a note.
  - Correction: Codex's "Save without typing writes empty data" is not true. The API ignores empty fields.

## High
| # | Finding | Where | Fix |
|---|---|---|---|
| H1 ✔ | **Add Clarification button does nothing.** `DialogTrigger asChild` returns the child without a click handler. | [Dialog.tsx:218](../../src/components/ui/Dialog.tsx#L218), `admin/problems/[code]/clarifications:94` (C) | Make `asChild` clone the child with an `onClick` that opens. |
| H2 ✔ | **Judge Block/Disable act on one tap**, which takes the judge out of the queue (the sweep's Disable click was stopped by the harness). | `judges/page.tsx:277–305`, `judges/[id]/page.tsx:367–392` (C B3, P F3) | `useConfirm` naming the judge, for block and disable. |
| H3 ✔ | **Batch upload replaces all test cases with no confirmation** when subtask points are empty. | `problems/[code]/data/page.tsx:181–195` (C B2) | Confirm with the problem and the current test count first. |
| H4 ✔ | **Turning off a user's 2FA or passkeys is one tap.** | `UserEditorModal.tsx:416,425` (C B4) | Danger confirm naming the user and factor. |
| H5 | **Disqualify / un-disqualify is one tap** and changes the scoreboard immediately. | `contests/[key]/participations/page.tsx:170–186` (C B5, P F4) | `useConfirm` with the participant name. |
| H6 | **Search boxes that do nothing**: languages, licenses, navigation bars, tickets. Ticket assignment search ignores the term and drops the current assignees. | (C B6–B7, P F2) | Send the term to the API and reset to page 1. Use EntityPicker seeded with the current assignees. |

## Medium — shared components (one edit fixes many pages)
- ✔ **Dialogs have no accessible name (58 of 72).** `DialogTitle`/`DialogDescription` register an id only if the caller passes one ([Dialog.tsx:143](../../src/components/ui/Dialog.tsx#L143)). Fix: `useId()` inside both. (C D1)
- ✔ **Focus trap counts disabled controls**, so Tab escapes 14 dialogs (phrase confirms, judge create, language/nav/taxonomy edit) and focus stays on the opener ([useFocusTrap.ts:10](../../src/hooks/useFocusTrap.ts#L10)). Fix: filter to enabled, visible elements. (C D2)
- ✔ **Focus not returned after close** (12 dialogs). Restore runs only when `isActive` flips, not on unmount. ConfirmDialog's `autoFocus` input is captured as the "opener". Fix: capture before focus moves, restore on unmount too, and drop `autoFocus`. (C D3)
- **No topmost-layer handling.** Two open dialogs both react to Escape, and EntityPicker's Escape also closes its parent dialog. (C D6)
- **Five hand-rolled modals** with no role, trap or Escape: contest tags, organization edit, batch rejudge, test-case editor, ticket assignment. They also sit at `z-50` over the navbar. (C D5, P F27)
- **No list search/filter field has a label** (about 20 pages), and icon-only buttons have no name (back arrows, flat pages, language limits, misc configs, achievement toggles). (P F5–F6)
- **Phone tap targets:**
  - breadcrumb 16px (44 of 45 routes), table row links 20px, sortable headers 16px;
  - EntityPicker chip remove 18px, Switch 36×20, checkboxes 13–20px;
  - clone-problem footer buttons 24px, 15 leftover `p-2` row buttons.
  
  Fix in `AdminShell` breadcrumb, `Table.tsx:90`, `Switch`, `EntityPicker`, plus a shared `Checkbox`/`IconButton`. (C, P F7–F8)
- **Error states:**
  - failed loads show "empty" or spin forever on about 13 pages; `groups` renders nothing;
  - detail pages report every failure as "not found";
  - many mutations fail silently, and Save buttons can be clicked repeatedly while saving.
  
  Fix: one `ErrorState` with Retry, an `onError` toast, and a pending guard. (C B10–B12, P F11)

## Medium — page bugs
- **Stale edit state:** after editing a config or language, "Add" reopens the old item and saves over it. (C B9)
- **Ticket notes:** an unsaved note is overwritten by background refetch. (C B13)
- **Contest clarification answers:** the draft is shared across questions, so an answer can be posted under the wrong question. (C B14)
- **Editorial:** a failed load shows a blank create form, and dates can't be cleared. (C B15)
- **Validation:** language-limit minimums aren't enforced, achievement IDs default to 0, and duplicate name-style ranks silently collapse. (C B16)
- **Filters and paging:** changing a filter keeps the old page number, which can leave an empty page; stale responses overwrite newer filters. (C B17, P F10)
- **Language-limit filter:** a deep-linked problem not on the first page shows all limits. (C B8)
- **Unlabelled fields:** translation and announcement form fields have no linked label. (C)
- **Hardcoded English:** clarification `alert()`s, ProblemForm submit text, ConfirmDialog/Dialog defaults. Clarification times use date-fns without the vi locale. (C B19, P F13–F14, F24)

## Low
- **Edge, not app:** React #418 hydration errors (about 1 load in 5 in the sweep). ✔ Cloudflare injects a hidden `cdn-cgi/content` link for bot-like clients (curl: 1, Chrome: 0). Real browsers are unaffected, so there is nothing to change in the repo. Turn off the bot "hidden link" injection only if it matters. (P F1)
- **Desktop layout:**
  - no `mx-auto` on the 1400px cap, so content is pinned left on wide screens, and 1024px is the most cramped width;
  - submissions filters are 115px wide at 1024;
  - the sidebar sticks 32px low;
  - there are two `<main>` landmarks. (P F15–F16, F22–F23)
- **Untranslated values:** Rescore has no confirm, while its siblings do. Raw enums are shown untranslated, and the API's English error text overrides translations. (P F18–F20)
- **Visual and consistency:**
  - sticky action cells don't match their row;
  - burst-flag source scrolls sideways at 1440;
  - plagiarism buttons are 32px on phones;
  - three table styles, six header styles and four confirm mechanisms. (P F21, F25–F26, F28)
- **Other:** after deleting the last row on a page, the list stays on an invalid page. (C B18)

## Not issues
Desktop sizes under 40px or under 16px are intentional (`h-11 sm:h-9`). "Delete" on contest tags and submissions does confirm. "Add rank" is an inline row and "Batch upload" is an inline mode, so neither needs a dialog.

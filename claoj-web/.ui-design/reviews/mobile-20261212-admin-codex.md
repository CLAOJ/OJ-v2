# Mobile UI/UX re-review — admin, 2026-12-12

Reviewed source at `48c97f2`: all **45 admin pages**, **35 admin components**, AdminShell/layout, supporting admin files, and relevant shared dependencies. Compared current source and merge diffs with the December 11 report.

**Result:** Of the 49 original findings, **13 are FIXED, 2 are CHANGED, and 34 are STILL OPEN**. Three new admin-facing issues are identified below.

No files were edited, builds run, or browser checks performed. Phone impacts below are source-derived; rendering, keyboard behavior, gestures, and measured contrast remain unverified.

Path abbreviations:

- **A/** = `src/app/[locale]/admin/`
- **C/** = `src/components/admin/`
- **U/** = `src/components/ui/`

## 1. Status of every December 11 finding

“CHANGED” means partially addressed, with a remaining part of the original finding.

| # | Original finding | Status and current source evidence |
|---|---|---|
| 1 | Participation table clips actions | **FIXED** — `A/contests/[key]/participations/page.tsx:98` now supplies `overflow-x-auto`. |
| 2 | Navigation-bars table clips actions | **FIXED** — `A/navigation-bars/page.tsx:209` now supplies `overflow-x-auto`. |
| 3 | Submission actions obscure table data | **STILL OPEN** — `A/submissions/page.tsx:429` retains unconditional `sticky right-0`; the nonwrapping action group starts at `:430`. |
| 4 | Misc-config table lacks horizontal scrolling | **FIXED** — `A/misc-configs/page.tsx:165` now supplies `overflow-x-auto`. |
| 5 | MOSS results table lacks horizontal scrolling | **FIXED** — `A/plagiarism/page.tsx:285` now wraps the table in `max-w-full overflow-x-auto`. |
| 6 | Pagination exceeds phone width | **FIXED** — `U/PaginationBar.tsx:74` hides distant page numbers below `sm`, `:91` reduces phone padding to `px-3`, and `:138` applies the visibility rule; the ordinary phone window is three numbers plus previous/next. |
| 7 | Shared editable controls default to 14px | **FIXED** — `U/Input.tsx:12`, `U/Select.tsx:16`, and `U/Textarea.tsx:12` now use `text-base sm:text-sm`. |
| 8 | Judges toolbar cannot reflow | **STILL OPEN** — `A/judges/page.tsx:134` remains `flex gap-2` without wrapping; the search wrapper at `:144` lacks `min-w-0`. |
| 9 | Judge cards force metadata and actions into columns | **STILL OPEN** — `A/judges/page.tsx:219` remains a horizontal outer row, the identity row at `:220` lacks `min-w-0`, and actions remain a parallel column at `:267`. |
| 10 | Organization modal paired fields and checkbox row are cramped | **STILL OPEN** — `C/OrganizationEditModal.tsx:207`, `:246`, and `:287` retain unconditional two-column grids; the checkbox row at `:247` does not wrap. |
| 11 | Organization modal footer does not reflow | **STILL OPEN** — `C/OrganizationEditModal.tsx:364` retains one horizontal footer, with another nonwrapping action group at `:377`. |
| 12 | User security rows cannot reflow | **STILL OPEN** — `C/UserEditorModal.tsx:615` keeps title/status and destructive action side by side; the title/status group at `:616` also does not wrap. |
| 13 | Problem settings checkboxes cannot wrap | **STILL OPEN** — `C/problem-form/SettingsSection.tsx:42` retains `flex items-center gap-4` around three settings inside a `p-6` panel. |
| 14 | Contest lock date and buttons compete for width | **STILL OPEN** — `A/contests/[key]/edit/page.tsx:189` remains a horizontal row; its input wrapper at `:190` lacks `min-w-0`. The new 44px input at `:197` fixes sizing, not layout. |
| 15 | Problem-data tabs lack overflow handling | **STILL OPEN** — `A/problems/[code]/data/page.tsx:256` remains `flex gap-2 border-b` without wrapping or horizontal scrolling. |
| 16 | Test-case toolbar clips bulk actions | **STILL OPEN** — `A/problems/[code]/data/page.tsx:538` retains `overflow-hidden`; the toolbar at `:539` does not wrap, and bulk buttons at `:545` and `:554` remain 32px high. |
| 17 | Long problem filenames crowd or hide delete | **STILL OPEN** — `C/problem-data/FilesTab.tsx:64` remains `flex-1` without `min-w-0`; filenames/paths at `:65–66` lack breaking rules inside the clipped wrapper at `:49`. |
| 18 | PDF upload input and button compete for width | **STILL OPEN** — `C/problem-data/PdfTab.tsx:120` retains a horizontal row; the file input at `:125` has `w-full` without `min-w-0`. |
| 19 | Clone dialogs nest fixed overlays inside Dialog | **STILL OPEN** — `C/CloneContestModal.tsx:57` and `C/CloneProblemModal.tsx:59` retain nested fixed overlays/panels inside the translated shared panel at `U/Dialog.tsx:86`; inner clone panels have no height limit. |
| 20 | Contest tag editor lacks viewport-height containment | **STILL OPEN** — `A/contests/tags/page.tsx:275–276` still vertically centers a panel without a maximum height or scrolling. |
| 21 | Ticket message layout overflows narrow bubbles | **STILL OPEN** — `A/tickets/[id]/page.tsx:205` reserves a 48px avatar; the bubble at `:213` retains `p-6` without `min-w-0`, and its header at `:216` does not wrap. |
| 22 | Admin drawer lacks modal focus behavior and a name | **STILL OPEN** — `A/AdminShell.tsx:237` declares `role="dialog"` and `aria-modal` without an accessible dialog name; the drawer implementation still has no focus trap, Escape handler, restoration, or scroll lock. |
| 23 | Admin drawer links and toggle are undersized | **STILL OPEN** — `A/AdminShell.tsx:172` combines 20px text line height with 12px vertical padding, producing approximately 32px links; `:256` gives the 20px hamburger only 12px padding. |
| 24 | Shared dialog height and scrolling structure | **CHANGED** — `U/Dialog.tsx:86` now uses `max-h-[calc(100dvh-2rem)]`, but still scrolls the whole `p-6` panel; header/close controls do not have a separate stationary region. |
| 25 | Shared dialog footers force one action row | **FIXED** — `U/Dialog.tsx:162` now uses `flex-col-reverse ... sm:flex-row`. |
| 26 | Batch-rejudge modal lacks viewport containment | **STILL OPEN** — `A/submissions/page.tsx:229–230` retains a custom centered modal without outer padding, maximum height, or internal scrolling. |
| 27 | Test-case editor uses competing height caps | **STILL OPEN** — `A/problems/[code]/data/page.tsx:326` caps the clipped panel at `80vh`, while `:356` separately caps the body at `60vh`; the header at `:328` does not wrap. |
| 28 | Organization and ticket assignment modals bypass shared semantics | **STILL OPEN** — custom overlays remain at `C/OrganizationEditModal.tsx:67` and `A/tickets/[id]/page.tsx:655`; the organization close control at `C/OrganizationEditModal.tsx:73` remains unnamed and 36px square. |
| 29 | Language editor keeps narrow multicolumn fields | **STILL OPEN** — `A/languages/page.tsx:191` and `:213` retain two columns; `:234` retains three columns on phones. |
| 30 | Blog/class/comment/flat-page editors keep paired phone fields | **STILL OPEN** — unconditional `grid-cols-2` remains at `A/blog-posts/page.tsx:427`, `A/classes/page.tsx:275`, `A/comments/page.tsx:421`, and `A/flat-pages/page.tsx:270`. |
| 31 | Limit/license/navigation editors keep paired phone fields | **STILL OPEN** — unconditional `grid-cols-2` remains at `A/language-limits/page.tsx:351`, `A/licenses/page.tsx:299`, and `A/navigation-bars/page.tsx:333`. |
| 32 | Organization/group/tag card headers cannot reflow | **STILL OPEN** — `A/organizations/page.tsx:87`, `A/groups/page.tsx:169`, and `A/contests/tags/page.tsx:146` retain horizontal identity/action layouts without the required shrinking/wrapping structure. |
| 33 | Plagiarism contest picker squeezes names | **STILL OPEN** — `A/plagiarism/page.tsx:211–218` retains one row with nonshrinking key/date and a fixed `w-24` phase. |
| 34 | Allowed languages remain cramped in two phone columns | **STILL OPEN** — `C/problem-form/AuthorsSection.tsx:65` retains `grid-cols-2 md:grid-cols-3`; labels at `:67–74` lack `min-w-0` and word breaking. |
| 35 | Dense list actions remain approximately 28px | **STILL OPEN** — raw `p-1.5` controls with 16px icons remain at `A/users/page.tsx:341`, `A/problems/page.tsx:252`, `A/contests/page.tsx:215`, and `A/registrations/page.tsx:209`. |
| 36 | Shared Button variants are undersized | **FIXED** — `U/Button.tsx:24–27` now supplies phone heights of 44px/40px/44px and a 44px icon square, retaining compact sizes through `sm:`. |
| 37 | Picker/tag chip removal targets are tiny | **STILL OPEN** — `C/EntityPicker.tsx:87–89` remains approximately 18px; `U/TagSelect.tsx:46–48` remains approximately 16px, inside the fixed 28px chip at `:38`. |
| 38 | Preview copy controls are discoverable only on hover | **FIXED** — `U/MathRenderer.tsx:61` now shows a 40px control by default, with hover hiding restricted to `md` and above. |
| 39 | EntityPicker lacks result keyboard navigation | **STILL OPEN** — `C/EntityPicker.tsx:110–115` still handles Escape and Enter selecting only `visible[0]`; there is no active-result index or `aria-activedescendant`. |
| 40 | Contest basic/schedule and grading-config labels are unlinked | **FIXED** — matching label/control associations now appear at `C/contest-form/BasicInfoSection.tsx:69–73`, `C/contest-form/ScheduleSection.tsx:59–64`, and `C/problem-data/ConfigTab.tsx:85–86`; the other editable fields in these sections have matching associations too. |
| 41 | Organization fields and submission filters have unlinked labels | **FIXED** — organization label/control associations begin at `C/OrganizationEditModal.tsx:195–199`; submission filter associations begin at `A/submissions/page.tsx:286–290` and cover all five filters. |
| 42 | File/announcement/translation/clarification icon actions lack names | **STILL OPEN** — unnamed controls remain at `C/problem-data/FilesTab.tsx:69`, `A/contests/[key]/announcements/page.tsx:186`, `A/problems/[code]/translations/page.tsx:205`, and `A/problems/[code]/clarifications/page.tsx:162`. |
| 43 | Tag color presets are unnamed 32px targets | **STILL OPEN** — `A/contests/tags/page.tsx:317–324` retains `w-8 h-8` buttons without accessible names or `aria-pressed`. |
| 44 | Organization request reasons are truncated | **STILL OPEN** — `A/organization-requests/page.tsx:118` retains `max-w-md truncate` without an expansion control. |
| 45 | Ticket/test-case Framer Motion ignores reduced motion | **STILL OPEN** — `A/tickets/[id]/page.tsx:196–198` retains `y` animation; `A/problems/[code]/data/page.tsx:321–324` retains scale/translation without a reduced-motion condition. |
| 46 | Primary admin actions hardcode white foreground | **FIXED** — `A/problems/page.tsx:141`, `C/ProblemForm.tsx:270`, and `C/ContestForm.tsx:284` now use `text-primary-foreground`. |
| 47 | Warning/success variants use raw palette colors | **CHANGED** — `U/Button.tsx:20–21` now uses semantic success/warning foreground tokens, but raw amber text remains at `C/UserEditorModal.tsx:181` and `C/JudgeRoutingFields.tsx:74`. |
| 48 | Pagination page-size/range text is 11px | **FIXED** — `U/PaginationBar.tsx:99` and `:164` use `text-xs`; the selector at `:107` inherits the shared 16px phone default. |
| 49 | Organization logo URL uses a general text keyboard | **STILL OPEN** — `C/OrganizationEditModal.tsx:307` retains `type="text"` without URL input hints. |

### December 11 systemic findings

These consolidate the numbered findings above; they are not additional issue counts.

| Pattern | Status |
|---|---|
| Shared input sizing | **CHANGED** — shared primitives are fixed at `U/Input.tsx:12`, `U/Select.tsx:16`, and `U/Textarea.tsx:12`; the newly introduced phone editor bypasses their sizing, as detailed in N1. |
| Shared pagination overflow | **FIXED** — the shared mobile window/padding change at `U/PaginationBar.tsx:74–91` reaches the ten admin consumers. |
| Four native tables without usable scrolling | **FIXED** — participation `:98`, navigation-bars `:209`, misc-configs `:165`, and plagiarism `:285` now provide horizontal scroll containers. |
| Unconditional editor grids | **STILL OPEN** — the concrete grids in findings 10 and 29–31 remain unchanged. |
| Seven custom/nested modal implementations | **STILL OPEN** — organization, tag, batch-rejudge, test-case, assignment, and both clone implementations remain outside a consistent shared modal structure; see findings 19, 20, and 26–28. |
| Primary-action foreground drift | **FIXED** for the reported `bg-primary text-white` pattern — the cited primary actions now use semantic foregrounds; residual warning text is separately tracked in finding 47. |
| Touch sizing across shared and raw controls | **CHANGED** — shared Button variants are fixed at `U/Button.tsx:24–27`, but raw list actions, picker removals, and the new phone-editor toolbar remain undersized. |

### Additional shared findings from the December 11 summary

- **FIXED — Dialog width-class parsing:** `U/Dialog.tsx:56` now uses the correctly escaped `\s+` and `\w+` expressions.
- **FIXED — Missing scrollbar utilities:** `src/app/[locale]/globals.css:259` and `:267` now define `no-scrollbar` and `custom-scrollbar`.
- **STILL OPEN — Confirmation dialog lacks a visible close control:** `U/ConfirmDialog.tsx:99–110` renders its header without `DialogClose`; defining a larger close primitive at `U/Dialog.tsx:180` does not insert it into callers.

## 2. New findings introduced by the merged work

### N1 — Medium: the new phone editor reintroduces 14px editable text

**Evidence:** `U/PhoneCodeEditor.tsx:30–33` sets the shared text-layer style to `fontSize: 14`; `:210` applies that inline style to the textarea. `U/CodeEditor.tsx:24–27` selects this editor on touch devices. Admin editorial editing reaches it through `A/problems/[code]/editorial/page.tsx:168–171`.

**At 360px:** the main editorial content field uses 14px text despite the explicit 16px phone-control rule. It is also inconsistent with the newly enlarged summary and metadata fields. This is a new control introduced in `3af725f`, rather than an unresolved default in Input/Textarea.

`src/components/providers/IosInputZoomFix.tsx:14–18` modifies the viewport meta tag on detected iOS devices; it does not change the editor’s font size. Its presence does not satisfy the 16px requirement.

**Concrete fix:** set both the textarea and highlighted text layer to 16px with a matching line height. Apply the same metrics to the gutter so caret, highlighting, and line numbers remain aligned. Keep Monaco’s desktop font setting unchanged.

### N2 — Medium: the new phone-editor toolbar has 36px touch targets

**Evidence:** `U/PhoneCodeEditor.tsx:165` defines every toolbar key as `h-9 min-w-9`; undo, caret movement, and symbol buttons consume that class at `:225–236`. The toolbar uses only `gap-0.5` at `:222`.

**At 360px:** frequently used editing actions have 36px-high targets with 2px gaps, below the required 40px minimum. This affects the admin editorial editor as well as the public code editor.

**Concrete fix:** change the shared key class to `h-10 min-w-10`, preserving `shrink-0` and horizontal scrolling. This single edit fixes every toolbar action without changing desktop Monaco.

The syntax-theme colors in this component fall within the brief’s syntax-theme exception and are not reported as theme-token violations.

### N3 — Medium: compact navbar height was not propagated into AdminShell

**Evidence:** `src/components/layout/Navbar.tsx:68` changed the navbar to `h-14 lg:h-16`. `A/AdminShell.tsx:243` still starts the mobile drawer at `top-16`, and `:251` still sticks the mobile section bar at `top-16`.

**At 360px:** the navbar content is now 56px high, while the admin drawer and sticky section bar retain a 64px offset. This leaves an approximately 8px mismatch below the navbar, including a strip where scrolled page content can remain visible above the admin section bar. The mismatch also applies to tablets below `lg`.

**Concrete fix:** change the mobile drawer and section-bar offsets to `top-14`. Retain the desktop sidebar’s `top-16` and its 64px height calculation at `A/AdminShell.tsx:230`, because the navbar remains 64px at `lg` and above. A shared responsive navbar-height variable would prevent this mismatch recurring.

### Merge seams checked without attributing unrelated changes to admin

| Area | Source result |
|---|---|
| Problem page tabs | Public statement/code/comments tabs do not repair admin problem-data navigation. The separate admin strip remains uncontained at `A/problems/[code]/data/page.tsx:256`. |
| PhoneCodeEditor | It **does** reach admin through the editorial editor at `A/problems/[code]/editorial/page.tsx:168`; N1 and N2 therefore belong in this report. |
| Problems filters | Admin still renders its own filters before the table at `A/problems/page.tsx:104–138`; the public list’s filter-toggle work does not apply here. |
| Submission filters/actions | Admin filters remain an always-present grid at `A/submissions/page.tsx:284`; the sticky action column remains at `:429`. The public submissions changes do not resolve either admin layout. |
| Pagination | The shared three-number phone window, 40px navigation targets, linked rows-per-page label, and 16px selector are present at `U/PaginationBar.tsx:74–157`. No new ordinary-window defect was found in this source review. |
| Rows-per-page availability | It remains optional: `U/PaginationBar.tsx:95` renders the selector only when `onPageSizeChange` is supplied. Calls such as `A/submissions/page.tsx:485` omit it. This is not a newly introduced mobile regression. |
| Test-case results | Admin submission detail uses its own scrollable native table at `A/submissions/[id]/page.tsx:350–379`; it does **not** use the changed public `TestCaseResults` grid. The admin test-case content modal retains the separate old height problem in finding 27. |
| Contest cards | Admin contests still use a scrollable table at `A/contests/page.tsx:132–133`; public contest cards do not replace this implementation. |
| Contest participation/editing | Participation scrolling is fixed at `A/contests/[key]/participations/page.tsx:98`; the lock-control row remains open at `A/contests/[key]/edit/page.tsx:189`. |

No other merge-introduced admin defect was established from the inspected source. Existing problems are retained in section 1 rather than relabeled as new regressions.

## 3. Top 10 fixes next, most impact first

| Rank | Fix | Concrete implementation and reach |
|---|---|---|
| **1** | Replace nested clone modal structures | In `C/CloneContestModal.tsx:57` and `C/CloneProblemModal.tsx:59`, remove the inner fixed overlays and render ordinary `DialogContent`, header, body, and footer. The current nested positioning/height behavior affects a core action from both admin lists and edit pages. |
| **2** | Collapse dense row actions on phones | Introduce one shared, named, at-least-40px action-menu trigger for submissions, users, problems, contests, and registrations. Start with `A/submissions/page.tsx:429`: use `static sm:sticky sm:right-0` and move its text-button group into the phone menu. Preserve desktop actions through `sm:`. |
| **3** | Finish shared Dialog scrolling and close behavior | At `U/Dialog.tsx:86`, use a bounded flex panel with a shrinking scrollable body and stationary header/close controls; reduce phone padding with `p-4 sm:p-6`. Insert a named close control into `U/ConfirmDialog.tsx:100`. The shared footer is already fixed. |
| **4** | Migrate the remaining custom modals | Route the organization editor (`C/OrganizationEditModal.tsx:67`), tag editor (`A/contests/tags/page.tsx:275`), batch rejudge (`A/submissions/page.tsx:229`), test-case editor (`A/problems/[code]/data/page.tsx:326`), and assignment dialog (`A/tickets/[id]/page.tsx:655`) through the corrected shared Dialog. This carries height, focus, Escape, and scroll-lock behavior together. |
| **5** | Fix AdminShell once for every admin page | At `A/AdminShell.tsx:172`, make mobile links at least 40px high; enlarge the toggle at `:256`; add a named drawer with focus trapping, restoration, Escape, and body scroll lock at `:237`. Correct mobile offsets at `:243` and `:251` to match the 56px navbar, retaining desktop offsets. |
| **6** | Standardize responsive editor field grids | Replace unconditional paired grids with `grid-cols-1 sm:grid-cols-2` in organization, blog, class, comment, flat-page, limit, license, and navigation editors; use `grid-cols-1 sm:grid-cols-3` for the language triple at `A/languages/page.tsx:234`. A shared field-grid component makes this default reusable. |
| **7** | Repair shared picker interaction | At `C/EntityPicker.tsx:87`, enlarge removal controls; at `:110`, implement active-result ArrowUp/ArrowDown/Enter behavior and `aria-activedescendant`; at `:136`, give options a 40px minimum height. Apply the removal-target fix to `U/TagSelect.tsx:38–48`, removing the fixed chip height. |
| **8** | Reflow problem-data controls | At `A/problems/[code]/data/page.tsx:256`, add horizontal tab scrolling and nonshrinking labels. Wrap the toolbar at `:539` and enlarge its bulk buttons. In `C/problem-data/FilesTab.tsx:64`, add `min-w-0` and break long paths; stack the PDF upload row below `sm` at `C/problem-data/PdfTab.tsx:120`. |
| **9** | Reflow judge controls and cards | Stack/wrap the toolbar at `A/judges/page.tsx:134`, give search `min-w-0 flex-1`, and change card rows at `:219` to `flex-col sm:flex-row`. Add shrinking text wrappers and a wrapping phone action row. |
| **10** | Correct the new phone editor’s shared metrics | At `U/PhoneCodeEditor.tsx:30`, use aligned 16px text-layer metrics; at `:165`, use 40px toolbar keys. These two shared edits fix both new editor findings and reach admin editorial editing through `U/CodeEditor.tsx:27`. |

All suggested responsive changes preserve existing desktop layouts with breakpoint overrides. That preservation is source-level intent; desktop rendering and phone keyboard behavior still require runtime verification.
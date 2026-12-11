Source review covered all **45 admin pages**, AdminShell/layout, **35 admin components**, and their shared UI dependencies. No files edited. Findings below are source-based; Safari/Chrome rendering, touch gestures, and measured contrast were not tested.

## Critical (page unusable/broken on phone)

- [contests/[key]/participations/page.tsx:98](src/app/[locale]/admin/contests/[key]/participations/page.tsx#L98) — The six-column participation table sits directly inside `overflow-hidden`; scores, status, and disqualification actions extend beyond the phone viewport and are clipped — Replace the wrapper’s `overflow-hidden` with `overflow-x-auto`, or use shared `Table`; hide secondary time columns with `hidden sm:table-cell`.

- [navigation-bars/page.tsx:209](src/app/[locale]/admin/navigation-bars/page.tsx#L209) — Seven columns with `px-6` padding exceed the available 328–382px before meaningful content fits; `overflow-hidden` clips the edit/delete column — Use shared `Table`, or insert `w-full overflow-x-auto` around the native table.

## High (major friction)

- [submissions/page.tsx:424](src/app/[locale]/admin/submissions/page.tsx#L424) — The sticky actions column contains three or four text buttons in one row, consuming most or all of a phone-width table viewport and obscuring submission data — Use `static sm:sticky sm:right-0` and collapse mobile actions into one `h-11 w-11` menu trigger.

- [misc-configs/page.tsx:165](src/app/[locale]/admin/misc-configs/page.tsx#L165) — The native table has no horizontal scroll container; long configuration keys and the action buttons are clipped by `overflow-hidden` — Replace the table with shared `Table`, or change the wrapper to `overflow-x-auto`.

- [plagiarism/page.tsx:285](src/app/[locale]/admin/plagiarism/page.tsx#L285) — The five-column MOSS results table has no scroll container; expanded LLM evidence increases its intrinsic width further — Wrap it in `max-w-full overflow-x-auto` and give long evidence text `break-words`.

- [PaginationBar.tsx:98](src/components/ui/PaginationBar.tsx#L98) — Five page buttons plus previous/next require at least **328px** including gaps; the surrounding `px-6` leaves only about **278px** at a 360px admin viewport — Show three page numbers below `sm`, retain five above it, and use `px-2 sm:px-6`.

- [Input.tsx:12](src/components/ui/Input.tsx#L12), [Select.tsx:16](src/components/ui/Select.tsx#L16), [Textarea.tsx:12](src/components/ui/Textarea.tsx#L12) — Shared editable controls default to 14px, triggering iOS focus zoom throughout admin forms — Change defaults to `text-base md:text-sm`.

- [judges/page.tsx:134](src/app/[locale]/admin/judges/page.tsx#L134) — Add, refresh, and search share a nonwrapping row; the search wrapper lacks `min-w-0`, so controls compete for phone width — Use `flex w-full flex-col gap-2 sm:flex-row`; give search `min-w-0 flex-1`.

- [judges/page.tsx:219](src/app/[locale]/admin/judges/page.tsx#L219) — Each judge card forces its icon, metadata, details button, and three actions into parallel columns — Use `flex-col sm:flex-row` on the outer row, `min-w-0` on the identity row, and `flex-row flex-wrap sm:flex-col` on actions.

- [OrganizationEditModal.tsx:242](src/components/admin/OrganizationEditModal.tsx#L242) — Two adjacent checkbox labels occupy half of an already narrow modal beside the slots field; their inner row never wraps — Use `grid-cols-1 sm:grid-cols-2` and `flex-wrap gap-3` for the checkbox group. Apply the grid fallback at lines 206 and 282 too.

- [OrganizationEditModal.tsx:357](src/components/admin/OrganizationEditModal.tsx#L357) — Delete, cancel, and save share a nonwrapping footer, with no mobile fallback — Use `flex flex-col-reverse items-stretch gap-3 sm:flex-row sm:items-center sm:justify-between`; make the inner action group `flex-wrap`.

- [UserEditorModal.tsx:615](src/components/admin/UserEditorModal.tsx#L615) — Security rows force title, status badge, and destructive action into one row inside the padded dialog — Use `flex-col items-stretch gap-3 sm:flex-row sm:items-center`; let the title/status group `flex-wrap`.

- [problem-form/SettingsSection.tsx:42](src/components/admin/problem-form/SettingsSection.tsx#L42) — Public, partial, and manually managed settings share a row without wrapping inside a `p-6` panel — Add `flex-wrap`, or use `grid grid-cols-1 gap-3 sm:grid-cols-3`.

- [contests/[key]/edit/page.tsx:189](src/app/[locale]/admin/contests/[key]/edit/page.tsx#L189) — The datetime input and lock/unlock buttons remain side by side; the input’s flex item cannot reliably shrink around native date-control width — Use `flex-col items-stretch sm:flex-row sm:items-end`, with `min-w-0` on the input wrapper.

- [problems/[code]/data/page.tsx:256](src/app/[locale]/admin/problems/[code]/data/page.tsx#L256) — Four problem-data tabs have neither wrapping nor horizontal scrolling — Add `overflow-x-auto` to the strip and `shrink-0 whitespace-nowrap` to each tab.

- [problems/[code]/data/page.tsx:537](src/app/[locale]/admin/problems/[code]/data/page.tsx#L537) — Test-case heading, download-all, and delete-all share a nonwrapping toolbar inside `overflow-hidden`; actions can be clipped — Use `flex flex-wrap gap-2`, with the heading `basis-full sm:basis-auto`.

- [problem-data/FilesTab.tsx:56](src/components/admin/problem-data/FilesTab.tsx#L56) — Unbroken filenames/paths expand the text column because it lacks `min-w-0`; the surrounding `overflow-hidden` can hide delete — Add `min-w-0 flex-1` to the text wrapper, `break-all` to paths, and `shrink-0` to icon/actions.

- [problem-data/PdfTab.tsx:120](src/components/admin/problem-data/PdfTab.tsx#L120) — A native file input and upload button remain in one row within a padded panel — Use `flex-col items-stretch sm:flex-row sm:items-center`, and give the input `min-w-0`.

- [CloneContestModal.tsx:55](src/components/admin/CloneContestModal.tsx#L55), [CloneProblemModal.tsx:57](src/components/admin/CloneProblemModal.tsx#L57) — Both place a second fixed overlay and panel inside shared Dialog’s translated, scrolling panel. Nested fixed positioning is constrained by that ancestor, and the inner panels have no height limit — Remove the nested overlays; use `DialogContent` with `max-h-[calc(100dvh-2rem)] overflow-y-auto`.

- [contests/tags/page.tsx:275](src/app/[locale]/admin/contests/tags/page.tsx#L275) — The tag editor is vertically centered without any maximum height or scroll region; the form can extend beyond short phone viewports or the keyboard — Use shared Dialog with `max-h-[calc(100dvh-2rem)] overflow-y-auto`.

- [tickets/[id]/page.tsx:212](src/app/[locale]/admin/tickets/[id]/page.tsx#L212) — Message cards combine a 48px avatar, gap, `p-6`, and a nonwrapping username/badge/actions/timestamp header; the bubble lacks `min-w-0` — Use `min-w-0 flex-1 p-3 sm:p-6`, make the header `flex-wrap`, and add `break-words` to message bodies.

## Medium

- [AdminShell.tsx:237](src/app/[locale]/admin/AdminShell.tsx#L237) — The mobile drawer declares a modal dialog but supplies no accessible name, focus trap, focus restoration, Escape handler, or body scroll lock — Reuse shared Dialog’s focus-management hook, add `aria-label`, and retain `max-w-[85vw] overflow-y-auto`.

- [AdminShell.tsx:172](src/app/[locale]/admin/AdminShell.tsx#L172) — Drawer links are approximately 32px tall with only `gap-0.5`; the hamburger is also 32px — Add `min-h-11` to drawer links and `h-11 w-11 inline-flex items-center justify-center` to the toggle.

- [Dialog.tsx:86](src/components/ui/Dialog.tsx#L86) — Shared dialogs use `90vh`, and the whole panel—including header and close controls—scrolls. Browser chrome and the keyboard reduce usable phone space — Use `max-h-[calc(100dvh-2rem)] flex flex-col overflow-hidden p-4 sm:p-6`, with `min-h-0 overflow-y-auto` on a dedicated body.

- [Dialog.tsx:161](src/components/ui/Dialog.tsx#L161) — Shared dialog footers always keep actions in one row; `Button` also forces `whitespace-nowrap`, so longer translations overflow narrow panels — Use `flex-col-reverse items-stretch sm:flex-row sm:justify-end`.

- [submissions/page.tsx:229](src/app/[locale]/admin/submissions/page.tsx#L229) — Batch rejudge uses a custom modal without viewport padding, a height limit, or internal scrolling — Replace it with shared Dialog using `w-full max-w-md max-h-[calc(100dvh-2rem)] overflow-y-auto`.

- [problems/[code]/data/page.tsx:326](src/app/[locale]/admin/problems/[code]/data/page.tsx#L326) — Test-case editor independently caps its outer panel at `80vh` and body at `60vh`; a wrapping header can exceed the remaining height and be clipped — Use `flex max-h-[calc(100dvh-2rem)] flex-col`, a wrapping `shrink-0` header, and `min-h-0 flex-1 overflow-y-auto` body.

- [OrganizationEditModal.tsx:67](src/components/admin/OrganizationEditModal.tsx#L67), [tickets/[id]/page.tsx:655](src/app/[locale]/admin/tickets/[id]/page.tsx#L655) — Organization and assignment modals bypass shared Dialog’s semantics and focus management — Migrate to shared Dialog; use `max-h-[calc(100dvh-2rem)]`, and give the organization close button an `aria-label` plus `h-11 w-11`.

- [languages/page.tsx:234](src/app/[locale]/admin/languages/page.tsx#L234) — ACE, Pygments, and extension fields stay in three columns inside a phone dialog; other field rows remain two columns — Use `grid-cols-1 sm:grid-cols-3` here and `grid-cols-1 sm:grid-cols-2` on the paired rows.

- [blog-posts/page.tsx:427](src/app/[locale]/admin/blog-posts/page.tsx#L427), [classes/page.tsx:275](src/app/[locale]/admin/classes/page.tsx#L275), [comments/page.tsx:421](src/app/[locale]/admin/comments/page.tsx#L421), [flat-pages/page.tsx:270](src/app/[locale]/admin/flat-pages/page.tsx#L270) — Editor field grids remain two columns on phones, leaving roughly 130px per field — Replace each unconditional `grid-cols-2` with `grid-cols-1 sm:grid-cols-2`.

- [language-limits/page.tsx:351](src/app/[locale]/admin/language-limits/page.tsx#L351), [licenses/page.tsx:299](src/app/[locale]/admin/licenses/page.tsx#L299), [navigation-bars/page.tsx:333](src/app/[locale]/admin/navigation-bars/page.tsx#L333) — These dialogs repeat the same narrow paired-field layout — Apply `grid-cols-1 sm:grid-cols-2` to their create/edit field grids.

- [organizations/page.tsx:87](src/app/[locale]/admin/organizations/page.tsx#L87), [groups/page.tsx:169](src/app/[locale]/admin/groups/page.tsx#L169), [contests/tags/page.tsx:146](src/app/[locale]/admin/contests/tags/page.tsx#L146) — Card headers keep identity and actions side by side without a shrinking text wrapper; long names crowd actions or overflow — Use `flex-col items-stretch gap-3 sm:flex-row`, `min-w-0 flex-1`, and `break-words` on names.

- [plagiarism/page.tsx:211](src/app/[locale]/admin/plagiarism/page.tsx#L211) — Contest picker rows reserve nonshrinking space for key, date, and a `w-24` phase, squeezing the contest name toward invisibility — Use a mobile `grid grid-cols-2`, give the name `col-span-2 min-w-0`, and change phase width to `w-auto sm:w-24`.

- [problem-form/AuthorsSection.tsx:65](src/components/admin/problem-form/AuthorsSection.tsx#L65) — Allowed languages remain two columns inside the padded problem form; long runtime names can overflow their cells — Use `grid-cols-1 sm:grid-cols-2 md:grid-cols-3`, `min-w-0`, and `break-words` on language labels.

- [users/page.tsx:341](src/app/[locale]/admin/users/page.tsx#L341), [problems/page.tsx:252](src/app/[locale]/admin/problems/page.tsx#L252), [contests/page.tsx:215](src/app/[locale]/admin/contests/page.tsx#L215), [registrations/page.tsx:209](src/app/[locale]/admin/registrations/page.tsx#L209) — Dense row actions use approximately 28px targets, commonly separated by only 4px — Use `h-11 w-11 p-0 inline-flex items-center justify-center`; collapse larger action groups into a mobile menu.

- [Button.tsx:24](src/components/ui/Button.tsx#L24) — Shared default/icon buttons are 36px high and small buttons 32px, spreading undersized targets across admin — Set mobile defaults to `h-11`, small to `h-10`, and icon to `h-11 w-11`; preserve compact desktop sizes with `sm:` overrides.

- [EntityPicker.tsx:87](src/components/admin/EntityPicker.tsx#L87), [TagSelect.tsx:46](src/components/ui/TagSelect.tsx#L46) — Chip removal targets are only 18px and 16px respectively — Use `h-10 w-10 shrink-0 inline-flex items-center justify-center`; remove TagSelect’s fixed `h-7` chip height.

- [MathRenderer.tsx:61](src/components/ui/MathRenderer.tsx#L61) — Problem preview code-copy buttons default to `opacity-0` and become visible on hover/focus, leaving no discoverable touch affordance — Use `opacity-100 md:opacity-0 md:group-hover:opacity-100 focus-visible:opacity-100` and `h-10 w-10`.

- [EntityPicker.tsx:110](src/components/admin/EntityPicker.tsx#L110) — The combobox supports Enter only for the first result; options have no keyboard navigation or active-descendant state — Add ArrowUp/ArrowDown selection and `aria-activedescendant`; give active options `bg-muted` and `min-h-11`.

- [contest-form/BasicInfoSection.tsx:69](src/components/admin/contest-form/BasicInfoSection.tsx#L69), [contest-form/ScheduleSection.tsx:59](src/components/admin/contest-form/ScheduleSection.tsx#L59), [problem-data/ConfigTab.tsx:85](src/components/admin/problem-data/ConfigTab.tsx#L85) — Visible labels are separate from controls without `htmlFor`/matching IDs; tapping the label does not focus the field and accessible names are missing — Add stable IDs and `htmlFor`; style controls `text-base md:text-sm`.

- [OrganizationEditModal.tsx:195](src/components/admin/OrganizationEditModal.tsx#L195), [submissions/page.tsx:286](src/app/[locale]/admin/submissions/page.tsx#L286) — Organization fields and submission filters repeat the unassociated-label pattern — Connect each label/control pair with `htmlFor`/`id`, retaining `block` labels and `w-full` controls.

- [problem-data/FilesTab.tsx:69](src/components/admin/problem-data/FilesTab.tsx#L69), [contests/[key]/announcements/page.tsx:186](src/app/[locale]/admin/contests/[key]/announcements/page.tsx#L186), [problems/[code]/translations/page.tsx:205](src/app/[locale]/admin/problems/[code]/translations/page.tsx#L205), [problems/[code]/clarifications/page.tsx:162](src/app/[locale]/admin/problems/[code]/clarifications/page.tsx#L162) — Icon-only delete/edit controls have no accessible names — Add contextual `aria-label` values and `h-11 w-11 p-0`.

- [contests/tags/page.tsx:316](src/app/[locale]/admin/contests/tags/page.tsx#L316) — Preset color buttons are unnamed 32px squares; selection is conveyed only by border/scale — Add `aria-label` containing the color, `aria-pressed`, `h-11 w-11`, and `focus-visible:ring-2 focus-visible:ring-ring`.

- [organization-requests/page.tsx:118](src/app/[locale]/admin/organization-requests/page.tsx#L118) — Request reasons are truncated without an expansion control, hiding information needed to review the request — Use `whitespace-normal break-words`, or add an accessible expand button with `min-h-10`.

- [tickets/[id]/page.tsx:196](src/app/[locale]/admin/tickets/[id]/page.tsx#L196), [problems/[code]/data/page.tsx:321](src/app/[locale]/admin/problems/[code]/data/page.tsx#L321) — These Framer Motion translations/scales do not check reduced-motion preferences; the global CSS duration override does not govern their JavaScript animations — Use `useReducedMotion()` to remove `y`/`scale` animations and set zero-duration opacity transitions.

## Low / polish

- [problems/page.tsx:141](src/app/[locale]/admin/problems/page.tsx#L141), [ProblemForm.tsx:270](src/components/admin/ProblemForm.tsx#L270), [ContestForm.tsx:284](src/components/admin/ContestForm.tsx#L284) — Primary actions hardcode `text-white` despite theme-specific foreground tokens — Replace with `text-primary-foreground`, preferably through shared `Button`.

- [UserEditorModal.tsx:181](src/components/admin/UserEditorModal.tsx#L181), [JudgeRoutingFields.tsx:74](src/components/admin/JudgeRoutingFields.tsx#L74), [Button.tsx:20](src/components/ui/Button.tsx#L20) — Warning/success styling uses raw amber/emerald colors instead of the existing semantic palette — Use `text-warning bg-warning/10 border-warning/30` and semantic success tokens; define foreground tokens for filled variants.

- [PaginationBar.tsx:83](src/components/ui/PaginationBar.tsx#L83) — Page-size choices and the range summary use 11px text — Use `text-xs` at minimum, preferably `text-sm` for interactive choices.

- [OrganizationEditModal.tsx:299](src/components/admin/OrganizationEditModal.tsx#L299) — The logo URL uses `type="text"`, giving phone users a general keyboard — Use `type="url" inputMode="url" autoCapitalize="none" spellCheck={false}` and `text-base md:text-sm`.

## Systemic patterns

- **Shared input sizing: 3 primitives, 24 direct admin consumers.** Fix `Input`, `Select`, and `Textarea` defaults together to `text-base md:text-sm`; migrate raw form controls to these primitives so the fix propagates.

- **Pagination overflow: 10 admin pages use PaginationBar.** Fix the shared component once with a three-number mobile window and `px-2 sm:px-6`.

- **Table containment: 4 native-table locations lack usable horizontal scrolling.** Standardize these on [Table.tsx:9](src/components/ui/Table.tsx#L9), whose wrapper already supplies `overflow-auto`; retain secondary-column hiding as a separate readability improvement.

- **Editor grids: 20 unconditional multicolumn grids across 9 form/editor files.** Introduce one shared field-grid component defaulting to `grid grid-cols-1 gap-4 sm:grid-cols-2`, with an explicit desktop three-column variant.

- **Modal consistency: 7 custom or nested-overlay implementations.** Route organization, tag, batch-rejudge, test-case, assignment, and both clone dialogs through shared Dialog; centralize dynamic-height scrolling, close targets, and focus management there.

- **Theme drift: 16 `bg-primary text-white` occurrences across 12 files.** Use shared Button’s semantic primary variant as the single source for filled primary actions.

- **Touch sizing: shared Button exposes 3 undersized variants, with additional raw controls bypassing it.** Establish mobile `min-h-10 min-w-10` sizing in shared controls and migrate icon actions to the shared icon variant.
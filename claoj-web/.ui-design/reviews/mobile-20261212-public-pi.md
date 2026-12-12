# Mobile UI/UX re-review — PUBLIC area, 2026-12-12

Source-only. Working dir `OJ-v2/claoj-web`. Phone = `< 640px` (`sm`), tablet up to `1023px` (`lg`).
Rules used: 16px form controls on phones · touch targets ≥ 40px · theme tokens only (raw palette
allowed for data colours / syntax themes / print) · every label linked to its control · no page-level
horizontal scroll · desktop (`≥ lg`) must not regress.

Head verified before writing: `@tailwindcss/typography` ships `pre { overflowX: auto }`
(`node_modules/@tailwindcss/typography/src/styles.js:1576`) but its `table` rule
(styles.js:1596-1601) has **no** overflow box, and `globals.css` adds none — so the 12-11 statement
finding is half-closed. `ui/Input`, `ui/Button`, `ui/Dialog`, `ui/ConfirmDialog`, `PaginationBar`,
`ui/PhoneCodeEditor`, `submissions/page.tsx:319`, `contest/…/ContestPageContent.tsx` (0 hits for
`sticky`) and `organization/…/manage/page.tsx:172` were read directly.

Counts: **FIXED 39 · STILL OPEN 69 · CHANGED 41** for the 149 re-checked 12-11 findings in scope, and
**NEW 79** (22 High `N1-N22`, 25 Medium `N23-N47`, 32 Low `L1-L32`) from the merged work.
Two 12-11 items are out of scope: `components/contests/ClarificationList.tsx` is
imported only by `admin/contests/[key]/clarifications/page.tsx:5`.

---

## 1. Status of every 2026-12-11 finding in scope

### Shared shell (`ui/*`, `navbar/*`, `layout/*`, `providers/*`, `globals.css`, `layout.tsx`)

| # | Finding | Status | Evidence |
|---|---|---|---|
| 1 | Statement overflows: no `.prose pre/table/.katex-display` scroll rule | CHANGED | `pre` now scrolls via the plugin (styles.js:1576); `.prose table` (styles.js:1596) and `.katex-display` still bare, `globals.css` adds none (grep `overflow` → only `:366` code rules) |
| 2 | `ConfirmDialog` has no close control | FIXED | `ConfirmDialog.tsx:157` `<DialogClose className="absolute right-2 top-2" ariaLabel={t('close')}/>`, header `pr-10` |
| 3 | `Dialog` `max-h-[90vh]` | FIXED | `Dialog.tsx:86` `max-h-[calc(100dvh-2rem)]`; `pb-[env(safe-area-inset-bottom)]` still absent |
| 4 | `PdfStatementViewer` `vh` sizing | CHANGED | modal variant now `h-full` / `flex-1 min-h-0`; inline still `max-h-[80vh]` (`PdfStatementViewer.tsx:109`) |
| 5 | PDF modal `X` sits on the viewer's own header | CHANGED | `ProblemPageContent.tsx:1028-1040` now `aria-label` + 40px, but still `absolute top-4 right-4` over `PdfStatementViewer.tsx:101-105`; panel is a raw `fixed inset-0` (`:1024`) — no Escape/trap/backdrop |
| 6 | `PaginationBar` row ≈328px inside `px-6` | FIXED | `PaginationBar.tsx:91` `px-3 sm:px-6` + `flex-col-reverse sm:flex-row`; `PHONE_PAGE_COUNT=3` (`:12`) + `max-sm:hidden` (`:138`); buttons `h-10`/`min-w-10` (`:125/:137/:157`) → ≈230px |
| 7 | `ui/Input` `h-9 text-sm` (iOS zoom) | FIXED | `Input.tsx:11-13` `h-11 sm:h-9 … text-base sm:text-sm` |
| 8 | `Select` / `Textarea` inherit 14px | FIXED | `Select.tsx:17`, `Textarea.tsx:15` — both `h-11 … text-base sm:text-sm` |
| 9 | 14px controls beyond the shared three | CHANGED | shared ones fixed; hand-rolled page strings mostly converted (`login:271/291`, `users:148`, `submissions:350/367`), but `h-8 … text-xs` reset/close pills survive (`submissions:330`, `problems:311/320`, `organizations:99`) |
| 10 | `ui/Button` every size under the floor | FIXED | `Button.tsx:24-27` `default h-11 sm:h-9`, `sm h-10 sm:h-8`, `icon h-11 w-11 sm:h-9 sm:w-9` |
| 11 | `PdfStatementViewer` icon buttons `title`-only | CHANGED | `:102-105` all carry `aria-label`, still `p-2` + 16px icon = 32px |
| 12 | `NotificationBell` icon buttons under 40px | CHANGED | `:147-148` bell has `aria-label`, still `p-2` ≈36px; `:253/:265` `p-1.5` + 14px ≈26px, `title`-only |
| 13 | `MobileMenu` drawer links ≈28px | CHANGED | `:100` top-level now `flex h-11 … px-3 text-base` (44px); children `:115` still `h-9` = 36px |
| 14 | `MobileMenu` no `aria-modal` / `overscroll-contain` | CHANGED | `:76` now `h-[100dvh] … overflow-y-auto`; still no `aria-modal="true"`, no `overscroll-contain` |
| 15 | `MobileMenu` admin grid ≈36px, `grid-cols-2` | CHANGED | `:204-230` cells now `p-3` ≈40px, still `grid-cols-2` + `text-xs` |
| 16 | `UserMenu` `100vh`, trigger ≈36px, quick links ≈26px | STILL OPEN | `UserMenu.tsx:101` `max-h-[calc(100vh-80px)]`; `:69` `px-3 py-1.5` ≈32px; `:142/:149` `px-2 py-1 text-xs` ≈26px |
| 17 | Footer safe-area insets missing | STILL OPEN | `Footer.tsx:105/:112` `fixed bottom-5 right-5` |
| 18 | Footer links ≈20px inline anchors | STILL OPEN | `Footer.tsx:65-69/:74-80` inside `space-y-2 text-sm`, no padding |
| 19 | `LanguageSwitcher` active state on the white card | CHANGED | `:38/:52` hex gone → `text-primary`, but still `bg-white/20` (≈2.9:1 in `.light`) |
| 20 | `text-white` on `bg-primary` | CHANGED | `LanguageSwitcher.tsx:71` + home tabs (`HomePageContent.tsx:196-208`) now `text-primary-foreground`; `Footer.tsx:107` `fill-white` remains |
| 21 | Raw palette in the navbar | STILL OPEN | `MobileMenu.tsx:247` `bg-red-500/10 text-red-400`; `UserMenu.tsx:117` `text-amber-600`, `:179` `text-red-400` |
| 22 | Dead `bg-primary-10` / `border-primary-50` | FIXED | 0 hits for `bg-primary-*` in `src`; `bg-primary-foreground` is the registered token |
| 23 | `RatingCircle` duplicate `clipPath` ids | STILL OPEN | `RatingCircle.tsx:19/:23` `id={rc-${rating}}` per instance, rendered per row at `users/page.tsx:240` |
| 24 | `UserLinks` ≈18px targets | STILL OPEN | `UserLinks.tsx:12` bare inline `<Link … hover:underline>` |
| 25 | `ui/Table` hover-only rows, no overscroll guard | STILL OPEN | `Table.tsx:55` `hover:bg-muted/50` only; `:9` `overflow-auto` without `overscroll-x-contain`; no mobile/sticky variant |
| 26 | `TagSelect` chip remove ≈20px | STILL OPEN | `TagSelect.tsx:38` `h-7` chip, `:46` `p-0.5` + `<X size={12}/>`; same at `submissions/page.tsx:414-417/:453-456` |
| 27 | `PaginationBar` page-size / range text 11px | CHANGED | `:98-107` now `ui/Select` (44px/16px) + `<label htmlFor>` (`:54`); range summary `:164` `text-xs`; select still `w-20 pr-8` |
| 28 | `Dialog` `.split(/s+/)` regex | FIXED | `Dialog.tsx:56` `.split(/\s+/)` |
| 29 | `DialogClose` 36px | FIXED | `Dialog.tsx:180` `h-10 w-10 inline-flex …` |
| 30 | `Alert` raw emerald/amber/blue | FIXED | `Alert.tsx:17-22` `bg-success/10 border-success/50`, `bg-warning/10`, `border-primary/50` |
| 31 | `Badge` raw palette | CHANGED | token `success`/`warning` added (`:18-19`); `bg-yellow-400`/`bg-orange-500` kept (`:21-22`) as verdict data colours — allowed by the brief |
| 32 | `PdfStatementViewer` stale width (no `ResizeObserver`) | STILL OPEN | `:66-70` measures on mount + `window.resize` only |
| 33 | `MathRenderer` per-sample Copy hover-only | FIXED | `MathRenderer.tsx:61` `h-10 w-10 … opacity-100 … md:opacity-0 md:group-hover:opacity-100 md:group-focus-within:opacity-100` |
| 34 | `notifications/page.tsx` mark-read/delete hover-only | FIXED | `notifications/page.tsx:234` `opacity-100 md:opacity-0 md:group-hover:…` |
| 35 | `BlogPostCard` "read more" hover-only | FIXED | `BlogPostCard.tsx:61` `opacity-100 md:opacity-0 md:group-hover/…` |
| 36 | `CommentActions` `⋮` menu unreachable on touch | FIXED | `CommentActions.tsx:31-34` `h-10 w-10 … md:opacity-0 …` + `aria-label={t('moreActions')}` |
| 37 | `SortableHeader` touch target | STILL OPEN | `SortableHeader.tsx:23-28` `<button>` with no padding/min-height; `aria-sort` added but the component is unused by the list pages |
| 38 | `vh` instead of `dvh` in overlays | CHANGED | `Dialog.tsx:86` + `MobileMenu.tsx:76` converted; `PdfStatementViewer.tsx:109`, `UserMenu.tsx:101`, `ProblemPageContent.tsx:507/:815/:1024` still `vh` |
| 39 | Raw palette / missing `--code-bg` | CHANGED | `--code-bg` defined (`globals.css:66/:107`) and registered (`:154`) and used (`ProblemPageContent.tsx:991`, `SubmissionSource.tsx:30`); `PhoneCodeEditor.tsx:172/:179` still `bg-[#1e1e1e]`/`bg-white` |
| 40 | `no-scrollbar` never defined | FIXED | `globals.css:259` `@utility no-scrollbar` (+ `:264` `custom-scrollbar`) |
| 41 | Reduced motion covers CSS only | STILL OPEN | `globals.css:244` media query only; 0 hits for `MotionConfig` in `src` (per-component `useReducedMotion` only in `Dialog.tsx:31`, `MobileMenu.tsx:27`, `UserMenu.tsx:11`) |
| 42 | `Toaster` stacks under the sticky header | STILL OPEN | `layout.tsx:179` `position="top-right"` vs `Navbar.tsx:67-68` `sticky top-0 z-50 … h-14` |
| 43 | No `viewportFit` / safe-area on the header | STILL OPEN | `layout.tsx:121-125` viewport has no `viewportFit`; header has no `pt-[env(safe-area-inset-top)]` |
| 44 | `TagSelect` select has no label | STILL OPEN | `TagSelect.tsx:58` `<select id={id}>`, no `<label>` in the component or in `TagsSection.tsx:27`; correct pattern is `PaginationBar.tsx:54/:98` |

### Problem page, submission detail, comments

| # | Finding | Status | Evidence |
|---|---|---|---|
| 45 | `TestCaseResults` 12-col grid unconditionally | FIXED | `TestCaseResults.tsx:59` `ROW_GRID` phone tracks `grid-cols-[1.75rem_1fr_3.5rem_3.75rem_3.25rem_0.75rem] … sm:grid-cols-12`, shared by header (`:208`) and row (`:74`) |
| 46 | Verdict cell cut to 2 glyphs | FIXED | `:86` `{tc.status}` `sm:hidden` vs `:87` localized name `hidden sm:inline` |
| 47 | Limits below the 72vh editor, Submit only in the editor header | FIXED | `ProblemPageContent.tsx:482` sticky phone tab row, `:733-757` limit/status badges in the statement header, `:798-802` `lg:hidden h-11 w-full` "write a solution", `:839-858` editor column with Submit always visible |
| 48 | 14px controls (markdown/comment/compare) | FIXED | `MarkdownEditor.tsx:181`, `CommentDialogs.tsx:101`, `SubmissionPageContent.tsx:444` all `text-base sm:text-sm` |
| 49 | Raw editor background | FIXED | `ProblemPageContent.tsx:991` `bg-code-bg`; `SubmissionSource.tsx:30` |
| 50 | Over-padded statement / clarification cards | FIXED | `ProblemPageContent.tsx:770` (no `p-4` below `lg`), `:783` `p-4 lg:p-6` |
| 51 | `CodeEditor` fixed 14px, Monaco swallows pinch-zoom | CHANGED | `CodeEditor.tsx:26-28` now routes touch to `PhoneCodeEditor`, but `PhoneCodeEditor.tsx:30-32` is `fontSize: 14 / lineHeight 21px` and `IosInputZoomFix.tsx:19` pins `maximum-scale=1` |
| 52 | `SubmissionDiffViewer` fixed-width rows overflow | CHANGED | `:94` outer row now `flex flex-col lg:flex-row`; `:103` `flex items-center gap-4` and `:151` `flex gap-4` still have no `flex-wrap` |
| 53 | `SideBySideDiff` `grid-cols-2` on phones | STILL OPEN | `SideBySideDiff.tsx:48/:60` unconditional; `DiffLine.tsx:40` fixed `w-12` gutter |
| 54 | `DiffLine` / `UnifiedDiff` polish | STILL OPEN | `DiffLine.tsx:40` `w-12`; `UnifiedDiff.tsx:41` `px-4` with hover-only striping |
| 55 | Hand-rolled language listbox a11y | STILL OPEN | `ProblemPageContent.tsx:876-906` `role="option"` `<li>` with click/Enter/Space only, no roving focus / `aria-activedescendant` |
| 56 | Composer / thread over-padding | STILL OPEN | `Comments.tsx:142` `p-8`, `:162` `p-10`; `CommentNode.tsx:88` `ml-4 … pl-4`, `:89` `p-6`, `:92` `w-12 h-12` avatar |
| 57 | Comment vote/reply targets ≈30px | STILL OPEN | `CommentNode.tsx:128-135` `px-3 py-1.5 text-xs`; `:143-147` reply is bare text |
| 58 | Revision list `max-h-96` | STILL OPEN | `CommentDialogs.tsx:185` inside a `max-h-[90vh]` panel |
| 59 | Copy-source ≈34px + uncaught clipboard | STILL OPEN | `SubmissionSource.tsx:41-48` `px-3 py-1.5`; `:22` `await navigator.clipboard.writeText` with no catch |
| 60 | `MarkdownEditor` toolbar `h-8 w-8` + `h-8` tabs | STILL OPEN | `:115/:139/:150`; `:121/:131` `flex-wrap` → 3-4 rows of chrome above the box |
| 61 | Compare field placeholder-only, no `inputMode` | STILL OPEN | `SubmissionPageContent.tsx:437-445` |
| 62 | Diff page: unbreakable token + double gutters | STILL OPEN | `submissions/diff/[id]/page.tsx:18/:33-36/:40` re-adds `p-8`/`p-4` inside `layout.tsx:171` `px-4` |

### List pages, tables, filters, pagination

| # | Finding | Status | Evidence |
|---|---|---|---|
| 63 | Problems name cell ~5 chars + row looks clickable | FIXED | `ProblemsPageContent.tsx:481-508` code column gone; `:530` `max-lg:relative` td + `:531` stretched link `max-lg:after:inset-0` |
| 64 | Six filters permanently expanded above the list | FIXED | `:301` `!filtersOpen && 'max-lg:hidden'`; toggle `:273-290` with `aria-expanded`, `aria-controls`, active-count badge `:285` |
| 65 | Reset button `h-9 text-xs` — submissions | STILL OPEN | `submissions/page.tsx:330` `h-8 px-3 … text-xs` (worse: now 32px) |
| 66 | Reset button — organizations | STILL OPEN | `organizations/page.tsx:99` `h-8 px-4 … text-xs` |
| 67 | Problems sidebar before the list | FIXED | `:210` `order-last lg:order-none` |
| 68 | Sortable `<th onClick>` — no button/keyboard | CHANGED | `:483-506` now emit `aria-sort` (`:485/:500/:504`) but still no `<button>`/`tabindex`; `SortableHeader.tsx` unused here |
| 69 | Submissions raw `<table>` instead of `ui/Table` | STILL OPEN | `:479-480` raw table inside a hand-rolled `overflow-x-auto` |
| 70 | Admin rejudge/detail actions unreachable on phone | STILL OPEN | `:563` `hidden sm:table-cell`, `:571/:579` `p-1.5` + 14px icon ≈26px, no `<sm` entry point |
| 71 | Status page 5 `whitespace-nowrap` columns | CHANGED | `status/page.tsx:75` now `border rounded-lg overflow-x-auto` (page no longer scrolls sideways) but `:89-94` keep every `whitespace-nowrap`, no column hiding, runtimes links `:97` ≈18px |
| 72 | Status double `container` padding | STILL OPEN | `status/page.tsx:47` inside `layout.tsx:171` |
| 73 | Status tab strip | CHANGED | `:48` `flex flex-wrap … w-full sm:w-auto`; tabs `:54-61` `px-3 py-2 text-sm` ≈36px |
| 74 | Users table fixed columns | CHANGED | `:177` `overflow-x-auto`, `:183/:227` `hidden sm:table-cell`, `:204` `max-md:max-w-0 max-md:w-full`; rank column not sticky |
| 75 | Ratings table columns | CHANGED | `:153/:156` `hidden sm:table-cell` (rating tab fits); streak tab `:216-225` still 4 always-visible columns (`w-20` + 2×`w-32`) |
| 76 | Ratings `p-24` skeleton/empty state | STILL OPEN | `RatingsPageContent.tsx:249/:257` |

### Contest area

| # | Finding | Status | Evidence |
|---|---|---|---|
| 77 | Contest problems table clipped (no scroll wrapper) | FIXED | `ContestPageContent.tsx:495` `overflow-x-auto`; `:503/:533` `hidden sm:table-cell`; `:499/:509` `px-2 md:px-10` |
| 78 | Contest problems table: Status column kept on phone | STILL OPEN | `:500` `w-10 md:w-32` + `sr-only md:not-sr-only` — only acRate got `hidden sm:table-cell` |
| 79 | Live scoreboard width (no hiding) | CHANGED | `:626` `overflow-x-auto custom-scrollbar` + `:630-749` `px-2 py-2.5 md:px-*`; `:635` `w-28` per problem still unconditional |
| 80 | Scoreboard sticky rank/user column | STILL OPEN | 0 hits for `sticky` in the file; `:630/:631/:666` unpinned |
| 81 | Scoreboard: no mobile AC-count column, `<thead>` not pinned | STILL OPEN | `:628-650` plain `<tr>`; `:758` `<tfoot>` `px-8` |
| 82 | Live total without `tabular-nums` | STILL OPEN | `:712` `text-xl tracking-tighter` (tabular-nums only at `:419/:645`) |
| 83 | Three scoreboard checkboxes ~13px | STILL OPEN | `:582/:591/:600` bare `accent-primary`, `text-xs` labels, `gap-1.5`; `:607` CSV `px-3 py-1.5` ≈28px |
| 84 | `text-[11px]` below the 12px floor | STILL OPEN | `ContestPageContent.tsx:645` (last sub-12px text in the contest area) |
| 85 | Contest tab strip | CHANGED | `:325` `gap-6 md:gap-10`, `:338` `py-3.5 md:py-6` → ≈44px; still no `role="tablist"`/`aria-selected`, no edge fade |
| 86 | `window.location.href` loses `?tab=`/`?user=` | STILL OPEN | `ContestPageContent.tsx:336` |
| 87 | Rank page: 7 fixed columns, nothing hidden/pinned | STILL OPEN | `rank/[problem]/page.tsx:88-94` `px-8`/`px-6` + `w-20/24/28/28/32/40` ≈870px; `hidden md:table-cell` = 0 hits, `sticky` = 0 hits; rows `py-6` ≈70px |
| 88 | Rank back-link ≈20px | STILL OPEN | `:57-63` `inline-flex gap-2 text-sm`, no padding |
| 89 | Contest stats doubled container padding | STILL OPEN | `stats/page.tsx:63/:73/:84/:92` inside `layout.tsx:171` |
| 90 | Contest stats `grid-cols-2` cards (~140px) | STILL OPEN | `stats/page.tsx:101` `grid-cols-2 md:grid-cols-4` + `p-4` → ~104px content |
| 91 | Contest stats bar rows (label ~40px) | STILL OPEN | `stats/page.tsx:163/:171/:193/:201` fixed `w-32` + `gap-4` + `w-16`, no `flex-1 min-w-0` |
| 92 | Contest stats `bg-white` | FIXED | `:122/:151/:181/:211` `bg-card`; `bg-blue-600`/`bg-green-600` are chart colours |
| 93 | Contest stats fetch `catch` swallows | STILL OPEN | `stats/page.tsx:46-56` → renders "contest not found" (`:73`) on failure |
| 94 | Contest stats raw `<a>` for locale link | CHANGED | `:218` raw `<a href>`; `localePrefix: 'never'` (`src/navigation.ts:6`) keeps the URL correct — only prefetch/scroll semantics lost (downgrade to Low) |
| 95 | Contest list had no responsive rules | FIXED | `ContestsPageContent.tsx:131` `table className="block md:table"`, `:132` `hidden md:table-header-group`, `:140` `tbody block md:table-row-group`, `:155` row `grid … md:table-row` — **one** table, no duplicated markup |
| 96 | Contest list `text-sm` search control | FIXED | `:284` `h-10 md:h-12 … text-base sm:text-sm` |
| 97 | Contest list icon-only `title` button | CHANGED | no icon-only `title` button remains; `title=` survives only at `RegisterButton.tsx:45` (has visible text) and `ContestPageContent.tsx:639` (decorative) |
| 98 | Calendar `grid-cols-7` + `min-h-[100px]` on phones | STILL OPEN | `calendar/page.tsx:125/:147`; the identical list is still rendered *below* (`:358` grid, `:369` list), both mounted |
| 99 | Calendar month nav never wraps | STILL OPEN | `:308` `flex items-center justify-between p-4`, `:318` `text-2xl`, `:323` Today |
| 100 | Calendar month chips ≈30px | STILL OPEN | `:344` `px-3 py-1.5 text-xs` |
| 101 | `MONTH_NAMES`/`WEEKDAY_NAMES` hardcoded English | STILL OPEN | `calendar/page.tsx:27-32`, used at `:127/:213/:221/:319` (dayjs dates *are* localised via `layout.tsx:154`) |

### Auth, tickets, settings, notifications

| # | Finding | Status | Evidence |
|---|---|---|---|
| 102 | 2FA backup-code block `bg-white` | FIXED | `TwoFactorSection.tsx:235` `bg-card`, `:237` chips `bg-muted` |
| 103 | `NotificationBell` dropdown row actions | STILL OPEN | `:253/:265` `p-1.5` + 14px icon ≈26px |
| 104 | `CredentialList` icon buttons | CHANGED | `:85/:112` now `size="sm"` → `h-10`; edit trigger `:112-121` still has no `aria-label` |
| 105 | Settings 7 tabs stacked vertically | FIXED | `settings/page.tsx:38` `overflow-x-auto … -mx-4 px-4 md:mx-0`, `:85` `scrollIntoView` |
| 106 | DangerZone destructive button had no `onClick` | FIXED | `DangerZone.tsx:98-106` opens a Dialog, `:155` confirm-phrase gate |
| 107 | `CredentialList` delete always targets `credentials[0]` | FIXED | `:151` `handleDelete(deletingId)`, `:127-128` |
| 108 | Hand-rolled 48×24 notification switch | STILL OPEN | `NotificationSettingsTab.tsx:27-44` (`w-12 h-6`, `ui/Switch` unused) |
| 109 | `web_on_submission_result` has no toggle | STILL OPEN | declared `:10`, only 3 rows rendered `:94-111` |
| 110 | Native `alert()` in settings | STILL OPEN | 19 calls / 9 files: `TwoFactorSection:66,82,98,112,119,121`, `NotificationSettingsTab:69`, `EmailVerificationSection:31,35`, `CredentialList:48,54,62`, `RegistrationForm:44,50`, `DataExportSettingsTab:37`, `PasswordChangeForm:55`, `APITokenSettingsTab:40,56`, `ProfileSettingsTab:74` |
| 111 | Settings cards-inside-cards | CHANGED | pane now `p-4 sm:p-8` (`settings/page.tsx:49`) but nesting kept (`APITokenSettingsTab:78/99/138`, `DataExportSettingsTab:50/67`, `WebAuthnSettings.tsx:44`) |
| 112 | `grid-cols-2` OAuth buttons | STILL OPEN | `login/page.tsx:338`, `register/page.tsx:235` (`length > 1 && 'grid-cols-2'`, no `sm:` gate) |
| 113 | Non-locale `next/link` on auth pages | FIXED | `forgot-password:11`, `reset-password:12`, `resend-verification:11`, `verify-email:11`, `email/change/confirm:5` all `@/navigation` |
| 114 | Ticket create Cancel+Create overflow | STILL OPEN | `ticket/create/page.tsx:243` `flex justify-end gap-4`, both `px-8 h-14` |
| 115 | Ticket bubble width / no word breaking | STILL OPEN | `ticket/[id]/page.tsx:111` `flex gap-4`, `:116` `w-12 h-12`, `:124` `p-6` with no `min-w-0` |
| 116 | Ticket meta row never wraps | STILL OPEN | `:130-134` `flex items-center gap-3` + mono `ml-auto` |
| 117 | Raw palette in settings | CHANGED | success banners now `bg-success` (`TwoFactorSection:225`, `EmailVerificationSection:47`); `amber-*` remains in `EmailVerificationSection:59-64`, `TwoFactorSection:232`, `APITokenSettingsTab:79/107`, `DataExportSettingsTab:89`, `ticket/[id]:195`, `TicketListContent:221` |
| 118 | Auth pages `min-h-[calc(100vh-12rem)] items-center` | STILL OPEN | `login:158`, `register:78`, `forgot:64/95`, `reset:72/104`, `resend:64/95`, `verify:47` |
| 119 | `verify-email` 3s auto-redirect with no cancel | STILL OPEN | `verify-email/page.tsx:31-34` |
| 120 | Login stray unlabelled divider | STILL OPEN | `login/page.tsx:364-369` (empty `absolute inset-0` wrapper paints a naked rule) |
| 121 | Unassociated `<label>`s (~15 fields, 8 files) | FIXED | `login:257/266/214`, `register:135/153/171/189`, `forgot:113`, `resend:104`, `TicketListContent:116`, `ticket/create:150/160/173/226`, `PasswordChangeForm:69/86/103` — residual placeholder-only fields: `webauthn` (N34) and the two ticket textareas |
| 122 | Missing `autoComplete` on auth/password fields | FIXED | `login:268/288`, `register:141/159/177/195`, `PasswordChangeForm:75/92/109` |
| 123 | `BlogPageContent` Share has no handler | STILL OPEN | `post/[slug]/BlogPageContent.tsx:155` `p-3` |
| 124 | Blog detail icon buttons `title`-only | STILL OPEN | `:110/:126` `p-1.5` + 20px icon |

### Home, profile, organizations, blog, misc

| # | Finding | Status | Evidence |
|---|---|---|---|
| 125 | Home `aside` leaderboards after the infinite feed | CHANGED | `HomePageContent.tsx:392` `w-full lg:w-80`, no `order-*`/`<details>`; only the ongoing-contests block was hoisted (`:184-190` `lg:hidden` card, `:395` `hidden lg:block`) |
| 126 | Home vote up/down ≈26px | STILL OPEN | `:259/:270` `p-1` + `size={18}`, `:252` `gap-0.5` |
| 127 | Home tab bar: no `role="tablist"`/`aria-selected` | STILL OPEN | `:191-213` two bare `<button>`s inside `overflow-hidden` |
| 128 | Home: unsized shields.io img, meta wrap, 12px footers | CHANGED | meta now `flex-wrap` (`:288`); img still `className="h-5"` only (`:578`, no width/height); footers `text-xs` (`:457`) |
| 129 | Profile identity sidebar above the tab bar | FIXED | `UserProfilePageContent.tsx:272` `max-lg:contents` + `:274/:332/:365/:394` `max-lg:order-1/2/4/3` |
| 130 | Profile six tabs / hidden scroll affordance | FIXED | `:399` `flex-wrap sm:flex-nowrap … py-2 max-sm:min-h-10`; `no-scrollbar` now real (`globals.css:259`) |
| 131 | Profile PP breakdown `grid-cols-3` clipping | FIXED | `:477-489` `grid-cols-1 sm:grid-cols-3` |
| 132 | Profile rating chart 400px / 10px ticks / `right:30` | CHANGED | `:729` `h-[240px] sm:h-[400px]`; ticks still `fontSize: 10` (`:746/:753`), `margin.right: 30` (`:734`), tooltip `max-w-[200px] truncate` (`:69`) |
| 133 | Profile heatmap: `title`-only dates + stray scrollbar | CHANGED | `:927-935` wrapper `overflow-x-auto overflow-y-hidden` + `w-max` + `role="img"`/`aria-label` (scrollbar bug fixed); per-cell date still `title` (`:950`) |
| 134 | Profile tables page-width | CHANGED | `:559/:791` wrapped in `overflow-x-auto custom-scrollbar`; still no `sticky left-0`, no `hidden sm:table-cell`, `px-6 py-4` kept (`:795-800`) |
| 135 | Profile `p-20` over-padding | CHANGED | avatar card now `p-4` (`:274`); empty state still `p-20` (`:257`) |
| 136 | Rating badge `text-white` | STILL OPEN | `UserProfilePageContent.tsx:837-840` |
| 137 | Achievement rarity `title`-only | CHANGED | `AchievementGrid.tsx:93` now visible `t('rarity', …)`; per-level holder counts still hover-only (`:44`) |
| 138 | Sub-12px text in achievements / streak | STILL OPEN | `AchievementGrid.tsx:67/:74/:86/:93`; `StreakCalendar.tsx:100/:118/:131/:135` |
| 139 | Org join-form hand-rolled inputs | CHANGED | `organization/[id]/page.tsx:502-513` `htmlFor="join-reason"` + `id` + `max-sm:text-base`, still hand-rolled instead of `ui/Textarea` |
| 140 | Org tab strip | CHANGED | `:591` `overflow-x-auto` added but still `flex` + `flex-1 whitespace-nowrap` and `sticky top-4` (see N38) |
| 141 | Org tables without scroll wrappers | CHANGED | `:105/:632` wrappers added; cells still `px-6 py-4`, columns `w-32`, no hiding/sticky |
| 142 | Org manage hand-rolled inputs/buttons | CHANGED | `manage/page.tsx:460-528` — every field now `htmlFor` + `id` + `max-sm:text-base`; buttons still hand-rolled |
| 143 | Manage icon buttons `title`-only ≈34px | STILL OPEN | `manage/page.tsx:267-278/:381-387` `p-2`, `title`, no `aria-label` |
| 144 | Manage tab strip (was already broken) | CHANGED (worse) | `:172-205` bare `flex gap-2 border-b`, no wrap/overflow → see N34 (High) |
| 145 | Double `container` padding: stats, runtimes ×2 | STILL OPEN | `stats/page.tsx:78`, `runtimes/page.tsx:32`, `runtimes/matrix/page.tsx:27` |
| 146 | Stats error swallowed as `-` | STILL OPEN | `stats/page.tsx:47-49` (no `failed` state, unlike `runtimes/page.tsx:35`) |
| 147 | Runtimes matrix: no sticky row header, 12 judge columns | STILL OPEN | `runtimes/matrix/page.tsx:73-75` |
| 148 | `error.tsx`: `<button>` inside `<Link>`, `min-h-[400px]` | STILL OPEN | `error.tsx:52-56`, `:26` |
| 149 | Users search control 14px | FIXED | `users/page.tsx:141-148` `htmlFor`+`id`, `h-11 sm:h-9 text-base sm:text-sm`; rank group still `h-9 text-xs` (`:163`) |

Out of scope (excluded from the counts): `ClarificationList.tsx:159/:116/:201` — imported only by
`admin/contests/[key]/clarifications/page.tsx:5`; the two textareas did gain `max-sm:text-base`
(`:116/:201`) but are still placeholder-only.

---

## 2. NEW findings from the merged work

### High

- **N1 · `src/components/ui/PhoneCodeEditor.tsx:30-32`** — the phone-only editor renders both layers at `fontSize: 14 / lineHeight 21px`, and `IosInputZoomFix.tsx:19` pins `maximum-scale=1`, so at 360px ~30 characters fit and there is no way to enlarge them (the brief's 16px rule, and the old CodeEditor finding, return here). Fix: `fontSize: narrow ? 16 : 14` with `lineHeight: narrow ? '24px' : '21px'` in the shared `TEXT` object (both layers read it, so the highlight stays aligned) using the `useMediaQuery` hook `CodeEditor.tsx:6` already imports.
- **N2 · `PhoneCodeEditor.tsx:165` (+ `:43`, `:216-224`)** — the symbol row is the keyboard replacement: keys are `h-9 min-w-9` (36px) with `gap-0.5`, and ~22-25 keys ≈ 840px inside 360px with `[scrollbar-width:none]` — 9 visible keys, 36px targets, mis-taps between `{` `}` `[` `]`, no scroll affordance. Fix: `h-10 min-w-10 sm:h-9 sm:min-w-9`, `max-sm:gap-1`, and wrap into two rows (`flex-wrap`) or add a right-edge fade.
- **N3 · `PhoneCodeEditor.tsx:172/:179`** — chrome hardcodes `bg-[#1e1e1e]`/`bg-white` although the merge added `--code-bg` (`globals.css:66/:154`) for exactly this surface, so the code tab is the one place the token sweep missed. Fix: `bg-code-bg` + a `--code-fg` token.
- **N4 · `PhoneCodeEditor.tsx:196-207`** — the textarea is `absolute inset-0 … overflow-hidden` inside a `w-max` row with `wrap="off"`, and nothing scrolls the container to the caret: typing past the visible area of a long file or a long line loses the caret with no way to find it. Fix: on caret/selection change compute line/column (`lineHeight 21`, measured char width) and set the scroll wrapper's `scrollTop`/`scrollLeft`; also re-scroll when the keyboard inset changes.
- **N5 · `ProblemPageContent.tsx:485-494`** — the three phone tabs (statement / code / comments) are the only navigation between panels and are `h-9` = 36px, 8px apart in a `bg-muted p-1` strip. Fix: `h-11` with `text-sm`, then retune the editor offset at `:841`.
- **N6 · `ProblemPageContent.tsx:841` + `PhoneCodeEditor.tsx:50-63`** — `100dvh` is the *layout* viewport, so the iOS keyboard (~290px) covers the editor: with the 56px header the typing area drops to ~100px and the symbol toolbar sits on top of the code. Fix: feed `useKeyboardInset(focused)` into the section height (`calc(100dvh - 9.5rem - inset)`), or render the Code tab as a `fixed` sheet sized off the visual viewport.
- **N7 · `ProblemPageContent.tsx:864-869`, `:460-464`, `:926-931`** — the phone editor chrome is `p-1.5` ≈314px wide at 360px: language `<select>` `h-9 text-sm` (36px/14px), Submit `px-4 py-2` ≈36px, Upload `size-9` = 36px. Fix: `h-11 text-base` on the select, `min-h-10`/`h-10` on Submit and Upload, `flex-wrap` below `sm`.
- **N8 · `ProblemPageContent.tsx:483-498` vs `:696-706`** — two `role="tablist"` trees (phone 3-tab, desktop 2-tab with the `wideTab` shim at `:447`): the phone buttons have no `id`/`aria-controls` while `panel-problem`/`panel-comments` (`:732/:806`) are labelled by tabs that are `hidden lg:flex`, so on a phone every panel points at a hidden tab. Fix: `id={`tab-${id}`}` + `aria-controls` on the phone buttons and render only the phone set below `lg`.
- **N9 · `TestCaseResults.tsx:59`, `:95-107`** — the new phone tracks give memory 60px (`128.00 MB` at 12px mono ≈ 65px) and score 52px (`12.5/100` ≈ 58px) inside an `overflow-hidden` card (`:186`), so values overlap or clip. Fix: memory `4.25rem`, score `3.75rem`, `#` down to `1.25rem`, or move memory+score into the expanded panel below `sm`.
- **N10 · `src/app/[locale]/submissions/page.tsx:319` + `:474`** — the wrapper carrying `!filtersOpen && 'max-lg:hidden'` also contains the problem verdict chart, so on a phone the `ResultChart` is invisible in the default state and only appears after opening the filter panel. Fix: move `{problemQuery && <ResultChart …/>}` below that wrapper; keep the `lg:grid-cols-[minmax(0,1fr)_14rem]` grid on a separate element around `#submission-filters`.
- **N11 · `submissions/page.tsx:248/:264`** — the only phone entry points to the list are `h-9` (36px): "Mine" and the Filters toggle (`px-2.5`, icon + count + chevron) are under the floor, and the toggle has no visible label (aria-label only at `:261`) — asymmetric with the problems page, which does show a label (`ProblemsPageContent.tsx:281`). Fix: `h-11 sm:h-9` on both plus visible text, or a shared `<FiltersToggle>`.
- **N12 · `ProblemsPageContent.tsx:433/:442/:447`** — `showTypes` / `showPoints` / `hasEditorial` are `h-4 w-4` inside auto-height `<label>` rows (~20px) — the new points/types columns can only be switched on through a 20px target inside a panel that is collapsed by default. Fix: `min-h-11 px-2 -mx-2 rounded` on each label, `size-5` checkbox; surface `showPoints` as a header chip outside the panel.
- **N13 · `ProblemsPageContent.tsx:465`** — the range slider is `h-1.5` (6px) inside an `h-10 lg:h-12` row, so the thumb hit area is ~6px and cannot be dragged with a finger. Fix: `h-6 sm:h-1.5` (or `py-4 -my-4`) so the box is ≥40px while the track stays thin.
- **N14 · `ContestsPageContent.tsx:203-243`** — the phone contest card's only action row: Join `:208` / Enter `:216` / Details `:227` `px-4 py-1.5 text-xs` ≈28px, virtual join `:237` `px-2 py-1` ≈24px, chevron `:241` `p-1.5` ≈30px, `RegisterButton size="sm"` ≈28px — every primary action is under 40px. Fix: `min-h-10 px-4 text-sm inline-flex items-center` on all four, `h-10 w-10 inline-flex items-center justify-center` on the chevron.
- **N15 · `ContestPageContent.tsx:626-648`** — the live scoreboard is ~1300px at 360px (`80 + 96 + 8×112 + auto`) with the identity column scrolling away (`sticky` = 0 hits) and `<thead>` unpinned, so panning loses the competitor and the headers. Fix: `sticky left-0 z-10 bg-card` on `:630/:631/:654/:666`, `hidden md:table-cell` on the per-cell time line (`:741`) plus one `sm:hidden` AC column, `<thead>` sticky inside `max-h-[70dvh] overflow-auto`.
- **N16 · `ContestsPageContent.tsx:155-160`** — the phone card row has `hover:bg-muted/30` and looks tappable, but only the name (`:158`) is a link. Fix: stretched-link overlay on the name cell for `<md` (pattern already in `ProblemsPageContent.tsx:531`).
- **N17 · `calendar/page.tsx:125-206` + `:358-369`** — 46px cells with `truncate` chips (2-3 glyphs) plus 500-600px of grid rendered *above* the identical list, both mounted. Fix: `hidden md:block` on the grid, `order-1 md:order-none` on the list, `md:grid` untouched.
- **N18 · `calendar/page.tsx:27-32`** — `MONTH_NAMES`/`WEEKDAY_NAMES` are hardcoded English in the `vi` locale and are used at `:127/:213/:221/:319/:345`, so Vietnamese users read "January"/"Sun"/"Jan". Fix: `new Intl.DateTimeFormat(locale, { month: 'short' })` / `{ weekday: 'short' }` in a memo (dayjs is already localised at `layout.tsx:154`).
- **N19 · `rank/[problem]/page.tsx:88-152`** — `px-8 py-6` on every cell → ≈870px table and ~70px rows (4-5 visible), nothing pinned. Fix: `px-2 py-2.5 md:px-8 md:py-6`, `hidden md:table-cell` on time/memory/language/date (`:91-94/:131-152`), `sticky left-0 bg-card` on rank + competitor.
- **N20 · `src/app/[locale]/organization/[id]/manage/page.tsx:172-205`** — three `px-4 py-2` tabs (`joinRequests` + count badge, `members`, `edit`) sit in a bare `flex gap-2 border-b` ≈500px against 328px available, and no ancestor has `overflow-x`, so the whole manage page scrolls sideways. Fix: `flex gap-1 overflow-x-auto no-scrollbar border-b` + `shrink-0 px-3 text-sm max-sm:min-h-11`.
- **N21 · `src/components/settings/webauthn/RegistrationForm.tsx:67-70`** — `whitespace-nowrap` (`Button.tsx:6`) + the 34-char vi label "Đăng ký thông tin xác thực WebAuthn" ≈294px inside a third-level nested card whose content box is 246px (296 pane − `p-4` − `p-4`), and `html`/`body` have no `overflow-x-hidden` → the button overflows the card and the page scrolls sideways. Fix: `w-full h-auto min-h-11 py-2.5 whitespace-normal text-center sm:w-auto` (or shorten the label).
- **N22 · `src/app/[locale]/ticket/[id]/page.tsx:111/:116/:124/:138-140`** — bubble text column is 328 − 48 avatar − 16 gap − 48 (`p-6`) = 216px, and the body is `whitespace-pre-wrap` with no `break-words`/`min-w-0`, so one pasted URL or stack trace widens the bubble and scrolls the whole page; `p-8` cards (`:157/:233`) leave 264px. Fix: `w-9 h-9` + `p-4 sm:p-6` on the bubble, `min-w-0` + `[overflow-wrap:anywhere]` on `:139`, `p-4 sm:p-8` on both cards.

### Medium

- **N23 · `ProblemPageContent.tsx:90-91`** — details-column links are `py-1.5`/`text-sm` ≈32px and `ibCls` is `size-8` = 32px, so every entry point under the statement (submissions, editorial, print, report, tickets) is under the floor. Fix: `py-2.5 sm:py-1.5`, `size-10 sm:size-8`.
- **N24 · `ProblemPageContent.tsx:545-556`** — the "reveal points" button is `px-1 -mx-1` around 13px text ≈20px tall: the only way to see points is a 20px target. Fix: `min-h-10 px-2` with the visible label + `ChevronRight`.
- **N25 · `ProblemPageContent.tsx:742-744` vs `:512-513`** — the same verdict is raw `emerald-500/amber-500` in the new phone badge and `bg-success/10 border-success/30` in the aside — two colours for one state, and raw palette against the token rule. Fix: `border-success/40 bg-success/10 text-success`, `border-warning/40 bg-warning/10 text-warning`.
- **N26 · `ProblemPageContent.tsx:955-960`** — the file-only drop zone is `p-6` with a `px-4 py-2` choose-file button and no keyboard path beyond it. Fix: `min-h-11 w-full` button, `p-4 sm:p-6`, hint at `text-xs`.
- **N27 · `PhoneCodeEditor.tsx:222-224`** — the toolbar is `fixed inset-x-0 z-[60]` with `[scrollbar-width:none]`, no safe-area/right inset, and `onPointerDown={keep}` (`:159`) kills scrolling inside the row; `z-[60]` also sits above the sticky tab bar (`ProblemPageContent.tsx:482`, `top-14 z-30`). Fix: `pb-[env(safe-area-inset-bottom)]`, `overscroll-x-contain`, drop below modal chrome.
- **N28 · `ProblemsPageContent.tsx:325-330`** — the status segmented control is `grid grid-cols-3 gap-2` inside 296px → ~97px cells holding un-truncated vi labels in a fixed `h-10` button, so labels clip. Fix: `grid-cols-1 sm:grid-cols-3`, `truncate px-1`, `aria-pressed`.
- **N29 · `submissions/page.tsx:543-545`** — the phone inbox row pins three fixed spans (`min-w-8`, `min-w-9`, `min-w-11` = 32/36/44px) inside `whitespace-nowrap`; `1234ms` at 12px tabular-nums is ~48px and overflows the 44px slot, squeezing the user link to ~150px. Fix: drop the `min-w-*`, use `tabular-nums` + `shrink-0`, let the row wrap (`flex-wrap gap-y-1`).
- **N30 · `ratings/RatingsPageContent.tsx:216-225`** — the streak tab keeps 4 columns on a phone (`w-20` + two `w-32` = 336px + user) with no `hidden sm:` and no truncation on the username cell (`:236`). Fix: `hidden sm:table-cell` on best-streak plus a `sm:hidden` combined cell, `max-md:max-w-0 max-md:w-full truncate` on the user column (mirror `users/page.tsx:204`).
- **N31 · `ratings/RatingsPageContent.tsx:131`** — search box is placeholder-only (`max-sm:text-base` is right, `py-2.5` + no `<label>`/`aria-label` is not) → fails the label rule. Fix: `<label htmlFor="ratings-search" className="sr-only">` or `aria-label`.
- **N32 · `users/page.tsx:113/:135/:163`** — three controls under the floor on a phone: contributors link `h-9`, reset `h-8 px-4 text-xs`, ranking buttons `flex-1 h-9 text-xs` (~95px each, icon + vi label). Fix: `h-11 sm:h-9`, `text-sm` on the ranking row.
- **N33 · `users/page.tsx:181`, `ratings/RatingsPageContent.tsx:144`** — the rank column is not sticky, so panning loses row identity; `ui/Table.tsx` has no sticky support at all. Fix: `sticky left-0 z-10 bg-card px-2 w-10` on the leading cell (then land it in `ui/Table.tsx`).
- **N34 · `status/page.tsx:75/:89-97`** — the table scrolls inside a box but without `overscroll-x-contain` the pan chains to the page, and ping/load stay visible, so all five nowrap columns still need panning on every refresh. Fix: `overscroll-x-contain` in `Table.tsx:9`, `hidden sm:table-cell` on ping/load, `flex-wrap` on the runtimes cell.
- **N35 · `ContestsPageContent.tsx:170-176`** — the phone card renders tag links as `<Badge className="text-xs h-4">` → 16px tap targets. Fix: `inline-flex h-8 items-center px-2 rounded` (keep `tag.color` as a data colour).
- **N36 · `ContestsPageContent.tsx:281-286`** — search field has a placeholder plus a decorative Search icon (`:279`) and no label. Fix: `<Label htmlFor="contest-search" className="sr-only">` + `id`.
- **N37 · `ContestPageContent.tsx:571-611`** — three bare checkboxes (~13px) plus a 28px CSV pill in a wrapping header; labels wrap the inputs (association OK) but targets are not. Fix: `size-5` at `:582/:591/:600/:816`, `py-2 px-1 rounded-md` labels, `min-h-10 px-3 text-sm` at `:607`.
- **N38 · `UserProfilePageContent.tsx:399` and `organization/[id]/page.tsx:591`** — `sticky top-4 z-10` under a `sticky top-0 z-50 h-14` Navbar (`Navbar.tsx:66-68`): the strip parks 16px down, i.e. behind the 56px header, so it is invisible while scrolling (profile is `max-sm:static`, so `sm`–`lg` is broken; the org strip is broken on phones too). Fix: `top-16` / `top-[calc(var(--nav-h)+0.5rem)]`.
- **N39 · `organization/[id]/page.tsx:591-597`** — five `flex-1 whitespace-nowrap` tabs cannot shrink below min-content, so "Bài nộp"/"Kỳ thi" sit off-screen in an `overflow-x-auto` strip with no fade or wrap. Fix: mirror the profile strip (`flex-wrap sm:flex-nowrap` + `no-scrollbar`).
- **N40 · `organization/[id]/page.tsx:105-170/:632-700`** — scroll-wrapped but `px-6 py-4` × 5-6 `w-32` columns ≈640px with no `sticky left-0`, so panning hides rank and username. Fix: `px-3 py-2 sm:px-6 sm:py-4`, `hidden sm:table-cell` on solved/points/pp, `sticky left-0 bg-card` on rank + member.
- **N41 · `organizations/page.tsx:71/:82`** — Reset is `h-8 text-xs` (32px/12px) and the Create CTA `h-9 text-xs` (36px) while every shared `Button` is now 44px on phones. Fix: `h-11 sm:h-8 px-4 text-sm sm:text-xs`, or route through `ui/Button`.
- **N42 · `settings/WebAuthnSettings.tsx:44` + `APITokenSettingsTab.tsx:78/99/138` + `DataExportSettingsTab.tsx:50/67` + `RegistrationForm.tsx:76`** — card-in-card-in-card: 328 → `p-4` (296) → `p-6 rounded-md border bg-card` (246) → `p-4 border rounded-lg` (214): ~112px of the 360px budget is spent on borders and insets. Fix: drop `border`/`bg-card` on the inner blocks (`settings/page.tsx:49` is already the card) with no desktop change.
- **N43 · `settings/OAuthSettingsTab.tsx:30-51/:54-71`** — row is `flex items-center justify-between p-4` with `w-12` logo + `gap-4` → ~110px description column, and the Connect button (`px-4 py-2`, 36px) is under the floor; `bg-white` (`:32`) / `bg-zinc-900` (`:56`) break tokens, one per theme. Fix: `flex-col items-start gap-3 sm:flex-row sm:items-center`, Connect `h-11 sm:h-9`, `bg-card` / `bg-foreground/90`.
- **N44 · `settings/account/TwoFactorSection.tsx:267-289`** — the two disable-2FA inputs are `type="password"` with placeholder only; the group label is a `<span aria-labelledby>` on the wrapper, so screen readers announce nothing per field and iOS shows CVC/strong-password heuristics. Fix: real `<label htmlFor>` per field, `inputMode="numeric"`/`autoComplete="one-time-code"` on the code, `autoComplete="current-password"` on the password.
- **N45 · `settings/NotificationSettingsTab.tsx:22-44`** — the switch is 24px tall × 48px wide, the row is `p-4` so the card is not tappable, and only the knob-height band is a hit area. Fix: `<Switch>` inside `<label htmlFor className="flex items-center justify-between gap-3 min-h-11">`.
- **N46 · `HomePageContent.tsx:400-420` vs `:340-380`** — "Upcoming Contests" renders twice: the events section is `hidden md:block` while the aside copy is ungated, so both show from `md` up (and twice inside the phone events tab); only the *ongoing* card got `lg:hidden`. Fix: gate the aside copy `hidden lg:block`.
- **N47 · `components/profile/SolvedBreakdown.tsx:164-168`** — 7 nowrap axis labels (`0.5–1 … 3.5+`) at `text-[11px]` in a ~296px card: below the 12px floor and ~295px of glyphs on a 284px track, so the last labels bleed out of the card at 360px. Fix: `text-xs` + hide alternate labels below `sm`, or 4 buckets under `sm`.

### Low

- **L1 · `ContestPageContent.tsx:547/:773/:776/:871/:877`** — `p-24`/`p-12` empty and loading states spend 96-192px of the 328px. → `p-6 sm:p-24`, `p-4 sm:p-12`.
- **L2 · `ContestPageContent.tsx:464-476`** — timeline card hardcodes `bg-zinc-900 text-zinc-100 border-zinc-800` in both themes with `bg-emerald-500`/`bg-rose-500` dots. → `bg-card border` + `--success`/`--destructive`.
- **L3 · `ContestPageContent.tsx:658-660/:694`, `rank:103-105`** — medal badges `bg-amber-700 text-white` / `bg-zinc-400 text-white` ignore `--primary-foreground`. → tokenised text colour.
- **L4 · `ContestPageContent.tsx:793`** — participation header keeps `px-4 py-4` while the scoreboard header was tightened. → same `px-2 py-2.5 md:px-4 md:py-4`.
- **L5 · `stats/page.tsx:165/:195`** — `bg-blue-600`/`bg-green-600` bars are legal data colours but ignore `--primary`/`--success`. → tokens.
- **L6 · `calendar/page.tsx:308-333`** — 40px chevrons + `text-2xl` month + Today in 296px with no wrap (prev/next aria-labels at `:313/:333` are fine). → `flex-wrap gap-2`, `text-xl min-w-0 truncate`, `Today` → `h-10 px-4`.
- **L7 · `rank/[problem]/page.tsx:57-63`** — back-link `inline-flex gap-2 text-sm` ≈20px. → `py-2 px-3 rounded`.
- **L8 · `PaginationBar.tsx:96-108`** — rows-per-page is a `text-xs` label + `w-20 pr-8` select (~36px usable text) and the bar is `flex-col-reverse`, so it stacks under the pager. → label `text-sm`, select `w-24 rounded-md`, keep `min-h-11`; `SelectOption` keeps `text-sm` on Android pickers (`Select.tsx:38`).
- **L9 · `ProblemsPageContent.tsx:286`, `submissions/page.tsx:270`** — filter-count badge `text-[11px]` + `min-w-5 h-5` chip inside a 40px button. → `text-xs`.
- **L10 · `ProblemsPageContent.tsx:519`** — skeleton `colSpan={5 + (showTypes?1:0) + (showPoints?1:0)}` under-reports the real header count (7 with both on) → ragged loading row. → compute from the rendered column list.
- **L11 · `ProblemsPageContent.tsx:562`** — trailing `<div className="pb-8" />` adds 32px of dead space below the pagination card. → drop it.
- **L12 · `submissions/page.tsx:239-274`** — header row puts a non-wrapping `h1` (`text-2xl`, icon `size-7`, no `min-w-0`) next to two toggles in `justify-between` (~280px of 328px). → `min-w-0 truncate`, `flex-wrap`.
- **L13 · `components/submissions/ResultChart.tsx:130-146`** — slice readout is hover/focus-only with `style={{outline:'none'}}`, and the caption is `text-[11px]`: a tap changes the hole text with no indication of which slice is selected. → `focus-visible` ring + an `aria-pressed` legend, `text-xs`.
- **L14 · `SubmissionDiffViewer.tsx:94-131/:151`** — `p-6` + `gap-4` leaves 280px while the view row needs ~310px, so the close button is pushed off-screen. → `p-4 sm:p-6`, `flex flex-wrap gap-2`, `hidden sm:inline` on the "View:" label, `h-10 w-10` close.
- **L15 · `SubmissionPageContent.tsx:351-379`** — three stat cards at 360px give 93px cells: `100.00/100.00 điểm` wraps to three lines and memory is `whitespace-nowrap` (~74px). → `grid-cols-1 sm:grid-cols-3` or `text-base tabular-nums` with the points sub-line hidden below `sm`.
- **L16 · `Comments.tsx:142/:153`** — `p-8` plus the MarkdownEditor chrome leaves ~264px of editor on the comments tab. → `p-4 sm:p-8` and collapse the toolbar behind a `<sm` toggle.
- **L17 · `ticket/[id]/page.tsx:130-134`** — username + OP badge + mono timestamp on a non-wrapping `flex` with `ml-auto` (~240px in a 216px bubble). → `flex flex-wrap items-center gap-x-3 gap-y-1`, `w-full sm:w-auto sm:ml-auto`.
- **L18 · `ticket/[id]/page.tsx:157-166`** — `p-8` + `text-3xl` title sharing a row with a `flex-shrink-0` Badge → ~156px title wrapping to 4-5 lines. → `p-4 sm:p-8`, `text-2xl sm:text-3xl`, `flex-col items-start sm:flex-row`.
- **L19 · `notifications/page.tsx:135-140/:157-166`** — "Mark all read" and 5 filter chips are `py-2 text-sm` = 36px and wrap to 3 rows. → `py-2.5`, `shrink-0` chips in an `overflow-x-auto no-scrollbar` strip (as in `settings/page.tsx:38`).
- **L20 · `notifications/page.tsx:13`** — `import Link from 'next/link'` drops `/vi|/en` on every notification tap. → `@/navigation`.
- **L21 · `login/page.tsx:437-442`** — TOTP input is `type="text"` with `autoFocus` but no `inputMode="numeric"`/`autoComplete="one-time-code"`; `autoFocus` also pops the keyboard over the heading. → add both attributes, drop `autoFocus`.
- **L22 · `settings/webauthn/CredentialList.tsx:76-101`** — the rename row packs `Input` + two 40px icon buttons into a `p-3 border` (272px) → the input drops to 176px and the edit trigger (`:112`) has no `aria-label`. → own row below the credential (`flex-col sm:flex-row`), add `aria-label`.
- **L23 · `settings/account/PasswordChangeForm.tsx:132-135`** (+ `ProfileSettingsTab:215`, `PreferencesSection:91`, `EmailChangeSection:84`) — submit buttons are `px-8`/`w-fit` without `w-full sm:w-auto`, and `EmailChangeSection` uses `w-fit` while siblings do not. → standardise on `w-full sm:w-auto h-11`.
- **L24 · `manage/page.tsx:223-232`** — request-state chips `px-3 py-1.5 text-sm` ≈32px are the only way to reach approved/rejected requests on a phone. → `max-sm:min-h-10 px-4`.
- **L25 · `organization/[id]/blog/page.tsx:120-127`** — search box placeholder-only, unlike users/organizations. → `sr-only` `<label>`.
- **L26 · `HomePageContent.tsx:198/:210`** — `hover:bg-white/5` on the inactive mobile tab (raw white, invisible in the light theme). → `hover:bg-muted`.
- **L27 · `post/page.tsx:215/:239/:253`, `BlogPostCard.tsx:24`, `UserProfilePageContent.tsx:617`** — raw `amber-*` survivors although `--warning` exists (`globals.css:60/:151`). → `text-warning`.
- **L28 · `streak/StreakCalendar.tsx:88-91`** — month prev/next are `p-1` + 16px icon ≈24px. → `p-2 min-h-10 min-w-10 grid place-items-center`.
- **L29 · `license/[key]/LicensePageContent.tsx:44-50`** — raw `license.link` in an `inline-flex` with no `break-all` → a long SPDX URL overflows 360px. → `break-all min-w-0`.
- **L30 · `UserMenu.tsx:69` + `NotificationBell.tsx:147`** — the bell (36px) and account trigger (~32px) are the only phone-visible header controls and both duplicate what the drawer already offers. → `h-11 w-11 inline-flex`, or hide below `xl` and rely on `MobileMenu`.
- **L31 · `Footer.tsx:107/:119/:127`** — `fill-white` on `bg-primary`; QR minimise/close are `px-1 text-sm` ≈26px. → `fill-primary-foreground`, `h-10 w-10`.
- **L32 · `NotificationBell.tsx:168`** — the phone panel offset `top-[4.5rem]` is hardwired to the new `h-14` bar and `inset-x-2` gutters with no safe-area. → `top-[calc(3.5rem+8px)]` + `px-[env(safe-area-inset-left/right)]`.

---

## 3. Top 10 to fix next (most impact first, shared-component fixes preferred)

1. **`globals.css` — one `.prose` overflow rule** (`.prose table`, `.prose .katex-display { overflow-x:auto; max-width:100% }`). Closes finding 1 and N-series blog/license/profile prose pages: `pre` already scrolls via the typography plugin (`styles.js:1576`), tables and equations still widen the whole document at 360px. One edit, every prose surface fixed.
2. **`ui/PhoneCodeEditor.tsx` sizing pass**: `fontSize 16 / lineHeight 24px` under `sm` (`:30-32`), keys `h-10 min-w-10` (`:165`), `bg-code-bg` (`:172/:179`), caret auto-scroll (`:196-207`), toolbar safe-area (`:222-224`). N1-N4 + N27 are the whole phone coding experience and one file.
3. **`ui/Table.tsx` mobile variant** — `px-3 py-2 sm:px-6 sm:py-3` defaults, `overscroll-x-contain` on the wrapper (`:9`), `active:bg-muted/50` (`:55`), `sticky left-0` support, then route the raw tables through it. One fix serves the scoreboard (N15), rank (N19), org tables (N40), users/ratings rank columns (N33), profile tables and the submissions list (finding 69) — 15 tables still hand-roll `hidden sm:table-cell`.
4. **Route every remaining hand-rolled icon/pill button through `ui/Button`'s new touch sizes** (`Button.tsx:24-27` already gives `h-11 sm:h-9` / `icon h-11 w-11`): contest-card actions (N14), tag badges (N35), home votes (126), manage approve/reject (143), blog votes/share (123/124), streak nav (L28), org Reset/Create (N41), request chips (L24), `SortableHeader` (37), `TagSelect` chip X (26), footer links (18). This single sweep closes ~10 of the 69 STILL OPEN findings.
5. **`submissions/page.tsx:319` — move `ResultChart` out of the `max-lg:hidden` filters wrapper** (N10), then make the phone filter/toggle pair `h-11` with a visible label (N11). Two-line edit that restores a whole feature on phones and makes the two filter toggles symmetric (`ProblemsPageContent.tsx:281` is the pattern to copy).
6. **`ProblemPageContent.tsx` phone-tab target + a11y pass**: `h-11` tabs (`:485-494`), `id`/`aria-controls` on them (`:483-498`), editor chrome sizes (`:864-869`), details links (`:90-91`), reveal-points button (`:545-556`), verdict tokens (`:742-744`), and feed the keyboard inset into the editor height (`:841`). N5-N8, N23-N26, N6.
7. **Contest area: sticky identity column + per-column hiding.** Scoreboard `sticky left-0 z-10 bg-card` + `hidden md:table-cell` + one AC column (`ContestPageContent.tsx:626-648`), rank page `px-2 py-2.5 md:px-8` + `hidden md:table-cell` (`rank/[problem]/page.tsx:88-152`), plus `tabular-nums` on the live total (`:712`) and `size-5` checkboxes (`:582/:591/:600`). N15, N19, findings 80-84.
8. **Kill the two page-level horizontal scrollers**: `manage/page.tsx:172-205` tab row (N20) and `RegistrationForm.tsx:67-70` (N21). Both break the whole page at 360px; the fixes are `overflow-x-auto no-scrollbar shrink-0` and `w-full whitespace-normal`.
9. **Calendar: list-before-grid + localised names.** `hidden md:block` on the 46px-cell grid with `order-1 md:order-none` on the list (`calendar/page.tsx:125-206`, `:358-369`), and `Intl.DateTimeFormat(locale)` replacing `MONTH_NAMES`/`WEEKDAY_NAMES` (`:27-32`). N17, N18, findings 98-101 — the phone calendar currently renders a grid twice the width of the list above it, in English.
10. **Settings width + feedback sweep.** Drop the inner `border`/`bg-card` on the four tab components (N42, ~112px of phone width back), replace the 19 `alert()` calls with the `toast` already imported in the same directory (finding 110), and use `ui/Switch` inside `min-h-11` label rows (N45, findings 108-109).

Runners-up: `layout.tsx:179` Toaster `top-center` + `viewportFit:"cover"` (42/43); `MotionConfig reducedMotion="user"` (41); `RatingCircle` `useId()` (23); `status/page.tsx:47` and `stats/runtimes` doubled `container` padding (72/145); `TicketPageContent` word-breaking (N22).
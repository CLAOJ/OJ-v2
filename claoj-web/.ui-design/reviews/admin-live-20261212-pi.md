# Admin panel live sweep review — pages/flags, hydration, i18n, desktop (claoj-web, 2026-12-12)

Reviewer: pi (read-only source review of the 90 live measurements in
`.ui-design/reviews/admin-live-20261212/pages.json`). Brief:
`.ui-design/reviews/brief-20261212-admin-live.md`. Dialogs/behaviour detail is the other
reviewer's; where I hit a dialog finding anyway I say so and keep it short.

All paths are relative to `claoj-web/`. Every claim below was checked against the file and line
cited; no builds and no edits were made.

## 0. Two facts that frame everything else

1. **The sweep ran in the English locale, not Vietnamese.** The breadcrumb it measured is
   `a[Admin] 37x16`; `src/i18n/vi.json` has `Admin.layout.adminLabel = "Quản trị"`, so the
   session cookie was `NEXT_LOCALE=en` (`src/navigation.ts:6-7`: `defaultLocale: 'vi'`,
   `localePrefix: 'never'`). The only Vietnamese string on every page is the document title,
   which is a hardcoded literal (`src/app/[locale]/layout.tsx:53-56`), not a translation.
   Consequence: English labels in the dump are **expected**, not an i18n bug. `en.json` and
   `vi.json` are in exact key parity (3284 leaves each, 0 one-sided), so "raw key" leakage is
   not observable. The real i18n findings are hardcoded literals, `date-fns` output, and raw
   API enums/errors (F13, F14, F19, F20).
2. **No admin page is server-rendered.** `src/app/[locale]/admin/AdminShell.tsx:168-172`
   returns a spinner whenever `loading || !allowed`, and `user` is `null` on the server
   (`src/components/providers/AuthProvider.tsx:41-42`), so `allowed` is always `false` during
   SSR. Every one of the 90 loads first paints a spinner and then does a client render. This
   is why no page-level or date-formatting code can be the hydration mismatch (section 2), and
   it is itself a finding (F17).

Baseline positives from the dump: `apiErrors` is empty on all 90 loads, `clippedNotInScroller`
is empty on all 90, and `pageOverflowX` is `0` at 360px on all 45 routes.

---

## 1. Automated flags: CONFIRMED / FALSE POSITIVE

### 1.1 `pageOverflowX` — FALSE POSITIVE (nothing overflows)
`0` on every `.m` load and `-15` on every `.d` load (the desktop `-15` is the scrollbar width
being subtracted — i.e. also no overflow). Cause: the shell is a flex row with a `min-w-0`
content column, `AdminShell.tsx:240` + `AdminShell.tsx:274` (`<div className="flex-1 min-w-0">`),
and every table sits in its own scroll box (`src/components/ui/Table.tsx:9`). No page-level
horizontal scroll anywhere in admin.

### 1.2 `clippedNotInScroller` — FALSE POSITIVE (nothing flagged)
Empty for all 90 loads. Nothing is cut off outside a scroll container.

### 1.3 `sidewaysScrollers` — CONFIRMED, and acceptable except on `/admin/burst-flags/[id]`
46 hits, all inner containers:
- `div.relative w-full overflow-auto` (15 pages) = `src/components/ui/Table.tsx:9`. A table
  that scrolls inside its card on a 294px-wide phone is the intended pattern; the page itself
  does not move. **By design, no action** — but see F7 for the tap-target cost of acting on
  those rows.
- Hand-rolled table wrappers (`div.border rounded-lg overflow-x-auto` etc.:
  `misc-configs` 508px content, `navigation-bars`, `participations` 867px, `name-styles` 851px,
  `problems` 1416px, `submissions` 1324px, `users` 1046px, `registrations` 623px) = same
  intent, different markup (see F25).
- **`/admin/burst-flags/7` has 5 sideways scrollers at 1440px as well** — five
  `pre.mt-1 max-h-80 overflow-auto` at `src/app/[locale]/admin/burst-flags/[id]/page.tsx:144`
  are 557-847px wide inside a 438-453px column (the `<pre>` lives in the first cell of a
  5-column `<Table>`, `:120-131`), so judge source scrolls horizontally *on desktop* and long
  lines are also unreadable because the `<pre>` has no `whitespace-pre-wrap`/`break-words`.
  That is F26.

### 1.4 `smallTargets` — mixed; three real groups, one by-design group
Desktop (`192x32` on all 45 pages) — **FALSE POSITIVE, by design**: the sidebar rows are
`'flex min-h-10 lg:min-h-0 … py-1.5 text-sm'` (`AdminShell.tsx:185`, same at `:230`), i.e. 40px
on phones, 32px on desktop for mouse use. The brief accepts this.

Mobile, by group:

| measured | verdict | cause |
|---|---|---|
| `a[Admin] 37x16` on 44 of 45 `.m` loads (+ `a[Contests] 53x16` on the create/edit pages) | **CONFIRMED** | breadcrumb: `AdminShell.tsx:293-299` — `<nav … className="mb-4 flex items-center gap-1.5 text-xs">` with a bare `<Link>` child, so the tap target is one 16px text line. The only `min-h-10` treatment in this file went to the drawer links (`:185`, `:230`, `:282`). |
| table row links `a[…] 20x20`-ish (60+ per big page: `problems.m` 1×`188x20`+…, `users.m` `button 127x20`, `contests.m` `162x20`) | **CONFIRMED** | the row's primary link is inline text in a cell: `Table.tsx:90` `'px-3 py-2 …'` (8px vertical padding) + `text-sm` link → 20px tall. Hand-rolled tables do the same (`users/page.tsx`, `problems/page.tsx`). |
| sortable header buttons `button[Points] 46x16`, `button[Start] 56x16`, `button[Joined] 61x16` | **CONFIRMED** | `src/components/ui/SortableHeader.tsx:24-30`: `<button className="inline-flex items-center gap-1 uppercase …">` with no padding/min-height. |
| `button[Remove <name>] 18x18` (contests create/edit, problems create/edit, judges/9, blog-posts, users, groups) | **CONFIRMED** | shared `src/components/admin/EntityPicker.tsx:85-89`: chip `pl-2 pr-1 py-0.5` + `<X size={14} />` button with `p-0.5` → 18px. |
| `button[Show auth key] 26x26` on `/admin/judges/9` | **CONFIRMED** | `src/app/[locale]/admin/judges/[id]/page.tsx:304-308`: `p-1.5` + 14px icon. |
| `button 20x20` (expand a log row) on `/admin/audit-logs` | **CONFIRMED** | `src/app/[locale]/admin/audit-logs/page.tsx:130`: `p-0.5 rounded hover:bg-muted` + 16px chevron. |
| `button 34x34`, `a 34x34` on organizations / contests tags / users / problems / contests | **CONFIRMED** | two different conventions: five pages got the merged 40px treatment by copy-pasting `p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex …` (`contests/page.tsx:215,224`, `problems/page.tsx:257,265,276,285`, `users/page.tsx:341,350,360,371,381,392`, `registrations/page.tsx:209,218`), while 15 other places still use plain `p-2` (`organizations/page.tsx:117,124`, `contests/tags/page.tsx:179,190`, `groups`, `problems/[code]/data`, …). 34px = 18px icon + 2×8px. |
| `button 27x30`/`29x30` ×357 on `/admin/achievements` (`.m`) | **CONFIRMED** | `achievements/page.tsx:287-299` (two per row, `className="text-sm px-2 py-1 rounded border"`) and the list is unpaginated (F12), so ~178 rows × 2 toggles. |
| `a[] 36x36` inside page headers | **CONFIRMED** | the icon-only back arrow, `contests/create/page.tsx:35-38` and 11 more (F6). |
| `button 294x36` ×19 on `/admin/plagiarism` | **CONFIRMED (minor)** | hand-rolled `h-8`/`px-4 py-2 text-sm` buttons, `plagiarism/page.tsx:242,249` and `:211`; 32-36px tall where `ui/Button` would be 40px at that width (`Button.tsx:24-25`). |
| `input 20x20 is_visible` / `input 16x16 Select comment` / `input 13x13 Diff selected` | **CONFIRMED but partial** | raw checkboxes: `AccessSection.tsx:58-64` (`w-5 h-5`) is wrapped in `<label className="flex items-center gap-2 cursor-pointer">`, so the real hit area is the whole label row (≈24px tall, much wider) — under 40px, but not 20px. The unlabelled ones are genuinely 13-16px: `problems/[code]/diff/page.tsx:135`, `submissions/page.tsx:362,392`, `comments/page.tsx:251,286,480`, `name-styles/page.tsx:105-114`, `JudgeRoutingFields.tsx:34`. → F8. |

### 1.5 `inputsUnder16px` — FALSE POSITIVE on desktop, one interesting mobile case
- Desktop hits are `ui/Input`/`ui/Select` with `text-base sm:text-sm`
  (`src/components/ui/Input.tsx:12`, `Select.tsx:19`) = 14px above 640px. That is the project's
  convention and the brief exempts it. Note the divergence that *creates* the flag on only some
  pages: the hand-rolled search inputs set `max-sm:text-base` on a plain `<input>` (so they stay
  16px at all widths, e.g. `contests/page.tsx:88-95`) while `ui/Input` shrinks to 14px. Same
  row, two behaviours → F9.
- The single mobile hit, `input[Colour]` on `/admin/name-styles` (`.m`), is
  `<input type="color" className="h-11 sm:h-9 w-10 …">` (`name-styles/page.tsx:88-94`): a 44px
  colour swatch with no text in it. **FALSE POSITIVE** (the rule is about text that makes iOS
  zoom).

### 1.6 `unnamedControls` — CONFIRMED (two distinct causes)
- `a.…p-2 hover:bg-muted rounded-xl` with only an `<svg>`, 12 routes (`contests/create`,
  `contests/[key]/edit`, `contests/[key]/participations`, `problems/create`,
  `problems/[code]/{data,diff,edit}` and the organization mirrors): the back arrow,
  `src/app/[locale]/admin/contests/create/page.tsx:35-38` — `<Link href="/admin/contests"
  className="p-2 hover:bg-muted rounded-xl transition-colors"><ArrowLeft size={20} /></Link>`.
  No `aria-label`, no text. The sibling pages that got it right show the intended pattern:
  `submissions/[id]/page.tsx:110` `aria-label={t('submissionDetail.back')}`.
- `button.… inline-flex items-center justify-center gap-2 …` ×5 on `flat-pages`,
  `language-limits`, `misc-configs` (both viewports): icon-only `ui/Button` row actions —
  `flat-pages/page.tsx:214-216` (`<Button variant="ghost" size="sm" …><Edit className="h-4 w-4"
  /></Button>`), `:217-223` (Trash2), `language-limits/page.tsx:265,273`,
  `misc-configs/page.tsx:203,211`.
- Plus `judges/[id]/page.tsx:163-166` (`p-2 rounded-lg hover:bg-card border`, a `+`
  add-runtime button) and the achievements `✓`/`-` toggles (`achievements/page.tsx:295-299`:
  `aria-pressed` but the accessible name is the glyph).

### 1.7 `unlabeledInputs` — CONFIRMED (one shared cause, ~20 pages)
Every hit is the list search box: `placeholder={t('...searchPlaceholder')}` with no `<label>`,
`aria-label`, or `title`. There are exactly **2** `sr-only` usages in the whole admin tree
(`plagiarism/AiTab.tsx:171,288`), so no admin list search is labelled. Examples:
`contests/page.tsx:88-95`, `problems/page.tsx:100-108`, `users/page.tsx`, `judges/page.tsx:148`,
`languages/page.tsx:355-359`, `flat-pages/page.tsx:168`, `blog-posts/page.tsx:246`,
`misc-configs`, `navigation-bars:201`, `organizations`, `problems/[code]/diff` (`Filter by
username`), `tickets/[id]:` the two reply/notes `<textarea>`s.
`select[select-one]` (no name at all): `language-limits/page.tsx:206-209` (a `<Select>` used as
the problem filter inside the search row — no `id`, no label, and unlike its siblings it has no
`aria-label` either) and two selects on `comments`.

### 1.8 `consoleErrors`
- `Failed to load resource: net::ERR_FAILED` — 31 of the 45 `.m` loads, **0 of 45 `.d`**.
  Cannot be attributed: the capture drops the URL. It is a subresource abort that only happens
  with the iPhone/touch emulation, i.e. a request cancelled by the page itself (react-query
  cancel on unmount, the `useWebSocket` `/api/events` upgrade, or a phone-only fetch), not a
  server error — `apiErrors` is empty on every load and the admin content rendered in all 31
  (`mainTextLen` 173-4017). Ask the sweep to log the failed request URL; until then this stays
  unattributed (Low, mentioned in F29).
- `Minified React error #418` — see section 2.

---

## 2. The React #418 hydration error

**Cause (high confidence): HTML injected in front of React's first node inside `<body>`, i.e.
Cloudflare's hidden-link/AI-labyrinth injection, not application code.** The app is exonerated
by construction, and the error's own arguments point outside React:

1. **No admin content exists in the server HTML, so no admin component can mismatch.**
   `AdminShell.tsx:168` returns the spinner for `loading || !allowed`; `user` is `null` during
   SSR (`AuthProvider.tsx:41-42` — `useState<User | null>(null)`, `loading = useState(hasSession)`),
   and `allowed` (`AdminShell.tsx:150`) requires `user`. Verified against the deployed HTML in
   the run: `<main id="main-content" …><div class="flex items-center justify-center
   min-h-[60vh]"><div class="animate-spin …"></div></div></main>` — the admin subtree, the
   tables, and every date string are all absent on the server. The only SSR'd parts are the
   root layout chrome (`src/app/[locale]/layout.tsx:154-190`: `DayjsLocale`, `IosInputZoomFix`,
   `ThemeProvider`, `AuthProvider`, `WebSocketProvider`, `ConfirmProvider`, skip link,
   `NameStyles`, `Navbar`, `ImpersonationBanner`, `RestrictionBanner`, `main`, `Footer`,
   `Toaster`) — and each of those is deterministic on both sides: all `typeof window` /
   `matchMedia` / `localStorage` reads are inside effects or come from a `useSyncExternalStore`
   server snapshot (`hooks/useMediaQuery.ts:18` `() => null`, `AdminWelcomeBanner.tsx:31`,
   `Footer.tsx:32`, `useIsClient.ts:7`), and the auth/query-driven components return `null` or
   the same markup while `user`/`data` are unset (`ImpersonationBanner.tsx:27`,
   `RestrictionBanner.tsx:28`, `NameStyles.tsx:86`).
2. **The error is an element ("HTML") mismatch, in a production build, with no diff.**
   `node_modules/react-dom/cjs/react-dom-client.development.js:5231-5256` builds
   `"Hydration failed because the server rendered " + (fromText ? "text" : "HTML") + " didn't
   match the client…" + diff`; the logged URL is `…/418?args[]=HTML&args[]=` — so
   `fromText === false` (a node/attribute difference, **not** a text difference: that rules out
   every `dayjs`/`Intl`/`Date.now`/`Math.random` theory, all of which produce the "text"
   variant, and rules out the `.m`/`.d` locale or timezone ideas) and `diff === ""`
   (`hydrationDiffRootDEV` is dev-only ⇒ production build). It is thrown as an uncaught
   `pageerror` and React then re-renders that subtree on the client.
3. **Why it is random across routes and viewports.** Every admin route shares the same `<body>`
   prefix, so whatever element is misplaced shows up on whichever routes the bot-detection layer
   treats oddly on that request — 11 of 45 `.d` loads and 6 of 45 `.m` loads in this run, with
   the *same* route failing on one viewport and not the other (`achievements.d` yes,
   `achievements.m` no) and no correlation with page content (it hit `redirects`, whose page has
   a `<h1>`, one input and one table, and `contests/[key]/participations`). Nothing in the app
   differs per request, so a per-request difference is required.
4. **Mechanism.** When the edge injects an element before React's first hydratable node inside
   `<body>` (Cloudflare's `/cdn-cgi/content?id=…` hidden `<a>` used by Bot Fight Mode / AI
   Labyrinth against non-browser-shaped requests), the first `hydrateInstance` type check
   compares `<a>` against React's expected node and takes the `fromText === false` path at
   `react-dom-client.development.js:5377`, i.e. exactly error #418 with `args[]=HTML`.

**Fix (one, outside this repo):** in Cloudflare for `claoj.edu.vn`, disable the bot/AI-labyrinth
hidden-link injection (Bot Fight Mode / AI Labyrinth / "Content Signals"), or add a
Configuration Rule for the host that skips it. No React change removes the error while anything
is injected into `<body>`. **How to confirm in one command** (from a machine that may reach the
site): `curl -s -H 'User-Agent: curl/8.4.0' https://claoj.edu.vn/vi/admin/users | grep -c
'cdn-cgi/content?id'` → 1, and `curl -s -H 'User-Agent: Chrome/131' … | grep -c …` → 0; the run
that produced these JSONs was a headless browser, the class the injection targets.

Rejected candidates, for the record (each checked in source): `Date`/locale formatting
(`src/lib/date.ts` — used only after data arrives; `formatAgoShort`'s `now = Date.now()` would
produce a *text* mismatch), `dayjs` global locale in `DayjsLocale.tsx:18` (set during render, so
identical on both sides; and admin content is not SSR'd), `useMediaQuery`/`ThemeToggle`
(server snapshots present), `NameStyles`/`RestrictionBanner`/`ImpersonationBanner` (`null` until
data), `sonner`'s theme snapshot (lands only on elements that render when a toast exists, and
that `<section>` has `suppressHydrationWarning`), and `<main>` inside `<main>`
(`layout.tsx:171` + `AdminShell.tsx:292` — invalid nesting, but browsers do not re-parent it, so
it cannot desync; still worth fixing, F23).

---

## 3. Findings the measurements cannot see

Severity: **High 4** (F1-F4) · **Medium 10** (F5-F14) · **Low 15** (F15-F29) — 29 findings total.

### High

**F1 — React #418 hydration on ~1 load in 5: Cloudflare injects an element before React's first `<body>` node.**
See section 2. Admin is 100% client-rendered, the error is an element-level mismatch with an
empty dev diff in a production build, and it appears on a random subset of routes per request.
*Fix:* turn off the edge's hidden-link/bot injection for this host (or skip it with a
Configuration Rule). Nothing to change in `claoj-web`.

**F2 — Three list pages have a dead search box: the admin types and nothing happens.**
`src/app/[locale]/admin/languages/page.tsx:355-359` binds `value={search}`/`onChange={setSearch}`
but the query is `adminLanguageApi.list(page, pageSize)` (`:77`) inside `useEffect(…, [page])`
(`:88`), so `search` never reaches the API and no keystroke re-fetches. Identical bug:
`licenses/page.tsx:41,171-173` vs `:60` (+ effect `:72`), `navigation-bars/page.tsx:39,201-203`
vs `:58` (+ effect `:67`). *Admin sees:* a search field that silently does nothing on the three
config pages, while the same-looking field works on ~10 other pages. *Fix:* add the search term
to the API call and the effect deps and reset `page` to 1 on change (or, better, convert all
three to `useListParams` + `useDebounce` like `contests`/`users`, which are correct by
construction). One extra note: `licenses`/`languages`/`navigation-bars` are small enough that
client-side filtering on the already-fetched page would also work, but then the pager must be
hidden while filtering.

**F3 — Every judge state change fires with no confirmation, while judge *delete* does confirm.**
`src/app/[locale]/admin/judges/page.tsx:277` (`unblockMutation.mutate`), `:286`
(`blockMutation.mutate`), `:296` (`enableMutation.mutate`), `:305` (`disableMutation.mutate`);
same four in `src/app/[locale]/admin/judges/[id]/page.tsx:367,375,384,392`. Delete at
`judges/page.tsx:390` does open `ConfirmDialog` (`:314`), and `JudgeRoutingFields` warns that a
blocked judge stops being routed. *Admin sees:* one mis-tap on a phone row (these are the
`34x34` icon buttons of F7/F25) silently takes a judge offline for the whole queue.
*Fix:* route block/disable (the two that stop work) through the existing
`useConfirm()`/`ConfirmDialog` with the judge name in the message; leave enable/unblock
undone-confirmed but flip the button's `aria-pressed` state, or confirm all four for
consistency. This is also the "Disable judge" behaviour recorded in the run notes.

**F4 — Disqualifying a contest participant is one unconfirmed tap.**
`src/app/[locale]/admin/contests/[key]/participations/page.tsx:180-186` `onClick={() =>
disqualifyMutation.mutate(row.participation_id!)}` and `:170-176` for undisqualify. Nothing else
on that page guards it and the scoreboard changes immediately. *Fix:* wrap both in
`useConfirm({ variant: 'danger' })` with the participant name (the row already has `row.user`),
same as `contests/page.tsx:222` does for delete.

### Medium

**F5 — No admin list/filter field has an accessible name; ~20 pages, plus 3 unlabelled selects.**
Evidence: the `unlabeledInputs` hits (1.7) and `grep -c 'sr-only' src/app/[locale]/admin` = 2.
`placeholder` is not a label (it disappears on input and is not exposed as a name by all
readers), and the search icon is decorative (`<Search className="absolute …" />` with no text).
*Fix (one edit each):* `src/components/ui/Input.tsx` cannot know the label, so add a
`src/components/admin/ListSearch.tsx`-style wrapper that renders `<label htmlFor={id}
className="sr-only">` plus the icon and takes `label`/`placeholder`, and replace the ~20 search
blocks with it (it also removes the 2-implementation divergence of F9). For the bare filters,
`language-limits/page.tsx:206` needs `id` + `<Label htmlFor>` or `aria-label={t(...allProblemsOption)}`.

**F6 — Icon-only controls with no accessible name (12 + 3 pages, 2 more places).**
Back arrows `a.p-2 …rounded-xl` (list in 1.6, e.g. `contests/create/page.tsx:35-38`), row
`ui/Button`s on `flat-pages/page.tsx:214-223`, `language-limits/page.tsx:265,273`,
`misc-configs/page.tsx:203,211`, `judges/[id]/page.tsx:163-166`, achievements toggles
(`achievements/page.tsx:295-299` — name is `✓`/`-`). *Admin sees:* VoiceOver reads "link",
"button" — unusable for an admin who needs the panel without sight. *Fix:* add
`aria-label={t('common.back')}` / `t('common.edit')` / `t('common.delete')` at each site; better,
add a tiny `src/components/ui/IconButton.tsx` that *requires* `label` and bake the 40px phone
treatment (F7) into it, then use it in the four shared spots (`EntityPicker`, sortable headers,
row actions, back arrow).

**F7 — Phone tap targets below 40px on the controls an admin uses constantly.**
Breadcrumb 16px (`AdminShell.tsx:293-299`, on 44 of 45 routes); table row links 20px
(`Table.tsx:90` + inline `text-sm` links); sortable headers 16px
(`SortableHeader.tsx:24-30`); `EntityPicker` chips 18px (`EntityPicker.tsx:85-89`); show-auth-key
26px (`judges/[id]/page.tsx:304`); audit-log expander 20px (`audit-logs/page.tsx:130`); back
arrow 36px and row icon buttons 34px on the 15 places that missed the merged 40px pass
(`organizations/page.tsx:117,124`, `contests/tags/page.tsx:179,190`, …); achievements toggles
`px-2 py-1` (`achievements/page.tsx:287-299`). *Fix, in order of leverage:* (a) `AdminShell`
breadcrumb — put `py-2 -my-2` (or `min-h-10 inline-flex items-center`) on the crumb links;
(b) `Table.tsx:90` → `'px-3 py-2 max-sm:py-3 …'` and add
`className="inline-flex min-h-10 items-center"` to the row's main link — that fixes the single
biggest group (60+ per large list) in two files; (c) `EntityPicker.tsx:85` → `p-1.5` (or
`max-sm:p-2`); (d) replace the 15 leftover `p-2` row buttons with the `min-h-10 min-w-10`
string already used on five pages, ideally via the `IconButton` of F6.

**F8 — Checkbox tap targets are 13-20px.**
`problems/[code]/diff/page.tsx:135` (default 13px), `submissions/page.tsx:362,392`,
`comments/page.tsx:251,286,480` (`h-4 w-4`), `name-styles/page.tsx:105-114`, and the shared
`JudgeRoutingFields.tsx:34` (`mt-0.5 h-4 w-4`) — 26 checkbox instances on the pages measured.
The contest-form ones (`AccessSection.tsx:58-64`, `w-5 h-5`) at least have the whole `<label>`
clickable but the row is still only ~24px tall. *Fix (one shared edit):* a
`src/components/ui/Checkbox.tsx` (`h-4 w-4 max-sm:h-5 max-sm:w-5` plus
`before:absolute before:-inset-2.5` hit-area padding, or `p-2 -m-2`), then swap the 6 files; for
the contest-form sections add `py-1.5` to the `<label>` wrapper.

**F9 — Two search-input implementations (and 4 control heights) in the same filter row.**
`problems/page.tsx:100-108` / `contests/page.tsx:88-96` / `users` / `submissions` are raw
`<input className="h-10 … rounded-xl … max-sm:text-base">`, while `blog-posts:246`,
`languages:357`, `flat-pages:168`, `navigation-bars:201` are `ui/Input` (`h-11 sm:h-9`,
`rounded-md`, `text-base sm:text-sm`). In one toolbar you can therefore get a 40px
`rounded-xl` 16px-text field next to a 36px `rounded-md` 14px-text field, and `ui/Select` is
`h-11 sm:h-10` (`Select.tsx:19`) while `ui/Button` is `h-11 sm:h-9` (`Button.tsx:24`).
*Fix:* the `ListSearch` wrapper of F5 also normalises this (one height, one radius, one
font-size, `max-sm:text-base`).

**F10 — Changing a filter keeps the old page number, so the list can jump to an empty page.**
`language-limits/page.tsx:111` `useEffect(…, [page, searchProblemCode, problems])` — fine that it
re-fetches, but `setPage(1)` is never called when `searchProblemCode` changes (only the search
box's Enter path resets, `:157` is `misc-configs`); `redirects/page.tsx:74`
`[page, debouncedSearch]` with a debounced search and no reset; `comments/page.tsx:82` deps plus
a submit-time reset at `:86`; `misc-configs/page.tsx:62` only re-fetches on `[page]` and resets
on Enter (`:157`). *Admin sees:* page 4 of 4, type a filter, get "no rows" while matches exist on
page 1. *Fix:* call `setPage(1)` inside the filter setters (what `useListParams` does for you —
`useListParams.ts:48` `go(1, …)`), or migrate these four pages to `useListParams`.

**F11 — 13 list pages have no error state; one renders nothing at all.**
No `isError` branch and no inline message + retry on: `achievements`, `blog-posts`, `burst-flags`,
`burst-flags/[id]`, `classes`, `comment-locks`, `comments`, `contests`, `contests/tags`,
`contests/[key]/participations`, `flat-pages`, `language-limits`, `languages`, `licenses`,
`misc-configs`, `navigation-bars`, `redirects`, `taxonomy`, `problems`, `tickets`,
`submissions/[id]`, `problems/[code]/{data,editorial,translations}` (all toast-only in a
`catch`, or silent). Worst case: `groups/page.tsx:156` — `groupsError ? null :` renders **nothing**
(the pane under the tabs is blank, no text, no retry). Compare the pages that do it right:
`audit-logs/page.tsx:116`, `users/page.tsx:227-228`, `registrations/page.tsx:139-140`,
`plagiarism/page.tsx:280`. *Fix:* one shared `<ErrorState onRetry>` (there is no `EmptyState`
component either — every empty state is hand-rolled), and use it in the `groupsError` slot plus
the react-query pages; the manual-fetch family needs an `error` state variable next to its
existing `loading`.

**F12 — Pagination is missing where the endpoint paginates, and there are three different bars.**
Missing on: `achievements` (`adminAchievementApi.list()`, `:88` — unpaginated, and the phone page
renders ~178 rows), `burst-flags`, `contests/tags` (client-side `filteredTags`), and
`contests/[key]/{announcements,participations}` (`page.tsx:98` renders the full ranking table),
`groups` members, `problems/[code]/{clarifications,translations,diff}`.
Shapes: `PaginationBar` (10 pages) vs hand-rolled "showing X-Y of Z + Prev/Next" (10 pages,
e.g. `flat-pages/page.tsx:236-256`) vs `tickets/page.tsx:317-331` (no total, `Page N` only) —
and tickets infers the last page from `disabled={tickets.length < 50}` (`:330`), so the last page
of a filtered-but-short list disables Next correctly only by luck, and the page size is
hardcoded. *Fix:* move the hand-rolled pagers to `PaginationBar` (its props already cover
totalless endpoints via `hasMore`), and pass the endpoint's `search`/filter args where the
search box is currently dead (F2).

**F13 — Hardcoded English that a vi admin sees, in three files.**
`src/app/[locale]/admin/problems/[code]/clarifications/page.tsx:61` `alert(err… ||
'Failed to create clarification')`, `:73` `'Failed to delete clarification'`, `:79`
`alert('Please enter a description')` — plus the delete button at `:164`
`onClick={() => deleteClarification(clar.id)}` has no confirmation at all (the page mixes
`alert` with a `Dialog` for create). `src/components/admin/ProblemForm.tsx:272`
`{isLoading ? 'Saving...' : (initialData?.code ? 'Update Problem' : 'Create Problem')}` — the
submit button of both problem create and edit. `problems/[code]/editorial/page.tsx:231-232`
`<option value="en">English</option>`. *Fix:* move the three `alert`s to `toast.error(t(...))`
(the Toaster is mounted, `layout.tsx:187`) and delete-confirm through `useConfirm`; add
`Admin.problemForm.submitSave/submitUpdate/submitCreate` to both JSON files (en+vi together,
they are parity-checked).

**F14 — Vietnamese admins get English relative timestamps on problem clarifications.**
`problems/[code]/clarifications/page.tsx:30` `import { formatDistanceToNow } from 'date-fns'`
and `:176` `formatDistanceToNow(new Date(clar.date), { addSuffix: true })` — date-fns v4 default
locale is `enUS`, so the vi UI prints "about 3 hours ago". Every other admin page uses
`dayjs` and the app locale (`src/lib/date.ts:20-40`, `DayjsLocale.tsx:18`). *Fix:* use
`formatDate(clar.date, 'relative')` (or `formatAgoShort`) and drop the date-fns import; the
`vi` dayjs locale is already loaded.

### Low

**F15 — Desktop has no overall max width, the cap it declares is dead, and 1024px yields the narrowest content.**
`src/app/[locale]/layout.tsx:171` `<main className="flex-grow container mx-auto px-4 py-5
lg:py-8">` — `container` emits **no CSS** in this project (Tailwind v4, `@import "tailwindcss"`,
no `@theme` `--container-*` / `container` config: `src/app/[locale]/globals.css:133-181`), so
`main` is full-bleed with 16px padding; `AdminShell.tsx:292` then caps at
`max-w-[1400px]` **without `mx-auto`**. Measured consequence: at 1440 the admin content column is
1104px (1440−32−240−64); at 1024 it is **688px** (1024−32−240−64) — the desktop layout switches
on at its most cramped width; above ~1664 the 1400 cap starts to bite and the block is pinned
left with dead space on the right. *Fix:* `AdminShell.tsx:292` → `mx-auto w-full max-w-[1400px]`
(and consider `lg:p-6` so 1024 gives back 32px), or make the sidebar `w-60` collapse to icons
below 1280.

**F16 — The submissions filter row gives each field 115px at 1024px.**
`src/app/[locale]/admin/submissions/page.tsx:284` `grid grid-cols-1 sm:grid-cols-2
lg:grid-cols-5` inside `p-6 gap-4`: (688−48−64)/5 ≈ 115px per field, so
`COMPILATION_ERROR`/`WRONG_ANSWER` in a `ui/Select` (`text-sm`, 12px chevron overlay) are
clipped; at 1440 the same field is 198px, so the row changes character between breakpoints.
*Fix:* `lg:grid-cols-3 xl:grid-cols-5`, or let the filter grid be
`grid-cols-[repeat(auto-fit,minmax(11rem,1fr))]`.

**F17 — Admin is client-rendered from a spinner: every navigation pays a spinner + `/user/me`.**
`AdminShell.tsx:168-172` (section 0). Nothing of the page is in the HTML, so the phone gets a
spinner, then layout, then content on every admin route. *Fix:* gate in the server layer —
read the session/permission in the layout (`layout.tsx` is already an async server component and
already awaits `params`) and pass `initialUser`/`allowed` into `AdminShell`, or render the
sidebar server-side and only the permission-gated items client-side.

**F18 — `Rescore` is the one submissions action with no confirmation.**
`src/app/[locale]/admin/submissions/page.tsx:444` `onClick={() => rescoreMutation.mutate(s.id)}`
while rejudge (`:433`) and abort (`:455`) go through `useConfirm`, and bulk actions
(`:155,195,212`) all confirm. *Fix:* same `useConfirm` call as rejudge.

**F19 — Raw API enums render untranslated.**
`burst-flags/[id]/page.tsx:149` `{s.verdict || '-'}` (the flag's own `status` two lines up is
translated with `t(flag.status)`), `problems/[code]/diff/page.tsx:155-157`
`<Badge>{row.result}</Badge>` + `{row.status}`, `plagiarism/AiTab.tsx:281` `{r.origin}`
(`generated`/`admin`) and `:357` in the dialog title. *Fix:* map through the `Submissions.status.*`
keys that already exist in both JSONs (`Submissions.status` has all 18), and add
`Admin.moss.origin.{generated,admin}` (2 keys × 2 files).

**F20 — Backend error text wins over the translation, in English.**
`src/lib/adminApi.ts:1223-1227` `adminErrorMessage()` returns `response.data.error` verbatim for
400/403/409, and the Go API's messages are English; ~20 admin call sites do
`toast.error(err.response?.data?.error || t('…'))`, so the Vietnamese fallback is only used when
the API returns nothing (`plagiarism/page.tsx:146,155,197,272,281`,
`contests/[key]/{announcements:49,edit:46}`, `problems/[code]/{edit:52,translations:55}`,
`contests/tags:80`, plus the `blog-posts/languages/licenses/misc-configs/navigation-bars/
language-limits/taxonomy` pattern). *Fix:* either map known server error codes to
`Admin.errors.*` keys in `adminErrorMessage` (keeping the raw text in a `title`/dev log), or at
least prefix with the translated context so the admin knows which action failed.

**F21 — Sticky action cells do not match their neighbours.**
`problems/page.tsx:205` (`bg-muted` on the sticky `<th>`) vs `:253` (`bg-card` on the sticky
`<td>`) against `thead`'s `bg-muted/30`, and the sticky `td` cannot show `hover:bg-muted/30`, so
scrolling right leaves a lighter block in the header and a hole in the hovered row. Same pair in
`contests/page.tsx:163,208`, `users/page.tsx:263,337`, `submissions/page.tsx:377,429`.
*Fix:* `bg-card` + `border-l` (or a `shadow-[-8px_0_8px_-8px]` separator) on both, and add
`group-hover:bg-muted/30` to the sticky cell.

**F22 — The desktop sidebar sticks 32px too low and every admin page scrolls even when short.**
`AdminShell.tsx:243` `sticky top-16 max-h-[calc(100vh-4rem)]` sits inside `main`'s `lg:py-8`
(`layout.tsx:171`), so the sticky box starts 32px below its resting position and jumps up 32px on
first scroll; `AdminShell.tsx:240` `min-h-[calc(100vh-4rem)]` ignores the same 32px top +
`py-8` bottom + footer, so the document is ~100vh+180px tall and even a 3-row page like
`/admin/name-styles` shows a scrollbar. *Fix:* `top-[calc(4rem+2rem)]` for the sticky element and
`min-h-[calc(100vh-4rem-4rem)]` (or drop the min-height and let the aside use
`sticky top-[6rem] max-h-[calc(100vh-6rem)]`).

**F23 — Two `<main>` landmarks per admin page.**
`layout.tsx:171` `<main id="main-content" tabIndex={-1}>` wraps `AdminShell.tsx:292`
`<main className="p-4 lg:p-8 max-w-[1400px]">`. The skip link targets the outer one, but the
inner one makes "main landmark" ambiguous for a screen reader. *Fix:* `AdminShell.tsx:292` →
`<div>` or `<section aria-label={t('layout.panelTitle')}>`.

**F24 — `ConfirmDialog`'s untranslated defaults, and a dead component full of English.**
`src/components/ui/ConfirmDialog.tsx:76-77` `confirmText = 'Confirm'`, `cancelText = 'Cancel'`;
`:186-202` `DeleteConfirmDialog` is unused repo-wide but hardcodes
`Are you sure you want to delete "…"? This action cannot be undone.` and
`confirmText="Delete"`. `src/components/ui/Dialog.tsx:208` `ariaLabel || 'Close dialog'`.
*Fix:* delete `DeleteConfirmDialog`, and make the defaults required props (or read
`useTranslations('Common')` inside `ConfirmDialog`, which is what `ConfirmProvider.tsx:44-45`
already passes explicitly).

**F25 — Three table implementations, six page-header shapes, four confirm mechanisms.**
`ui/Table` on 14 pages vs hand-rolled `<table>` on 15 (`audit-logs:99`, `contests:134`,
`participations:98`, `misc-configs:166`, `name-styles:57`, `navigation-bars:210`, `admin/page:171`,
`plagiarism:286`, `plagiarism/AiTab:164`, `problems:161`, `problems/[code]/diff:90`,
`registrations:145`, `submissions:357`, `submissions/[id]:352`, `users:234`), so header density
alternates between `h-9 px-3` (`Table.tsx:76`) and `px-4 py-2.5`/`px-6 py-4`. Headers: five
distinct patterns with h1 at `text-3xl font-bold` / `font-semibold` / `text-2xl` (and
`tickets/page.tsx:61` at `text-4xl md:text-5xl tracking-tighter`, `burst-flags:30` at
`text-lg`). Confirmation: `ConfirmDialog` / `useConfirm` / hand-rolled `<Dialog>` (9 pages) /
`window.confirm` (`contests/[key]/edit/page.tsx:76`) — `submissions/page.tsx` uses both
`useConfirm` and `ConfirmDialog` on the same page (`:197,445,465` vs `:212`). *Fix:* one
`AdminPageHeader` and one `AdminTable` (thin wrapper over `ui/Table` with the sticky/hover
behaviour), plus the `useConfirm` rule; a page-by-page migration is not needed for the report to
be actionable, the two shared components are.

**F26 — `/admin/burst-flags/[id]`: judge source scrolls sideways on desktop and wraps nowhere.**
`burst-flags/[id]/page.tsx:144` `<pre className="mt-1 max-h-80 overflow-auto rounded bg-muted
p-2 text-xs">{s.source}</pre>` inside a 5-column `<Table>` first cell (measured 438-453px wide,
content 557-847px, 5 scrollers at 1440px). The same content in `submissions/[id]` is fine.
*Fix:* `whitespace-pre-wrap break-all` (or move the source into a `<TableCell colSpan>` row under
the submission, and cap it with `max-h-64`).

**F27 — Five hand-rolled modals bypass `ui/Dialog` (cross-ref: the dialog reviewer).**
`problems/[code]/data/page.tsx:326` (`max-w-4xl max-h-[80vh]`), `tickets/[id]/page.tsx:656`,
`submissions/page.tsx:229`, `contests/tags/page.tsx:275`, `OrganizationEditModal.tsx:67` — plain
`fixed inset-0 z-50` layers, so no `[data-dialog-body]` scrolling, no focus trap, no Escape, and
`z-50` collides with the sticky navbar (`Navbar.tsx:66`) and sits above the admin drawer
(`AdminShell.tsx:252` `z-40`). *Fix:* convert to `Dialog`/`DialogContent`; that is the same edit
the merged `data-dialog-initial-focus` work made for the clone modals.

**F28 — Phone-only 32-36px hand-rolled buttons and 12px text on `/admin/plagiarism`.**
`plagiarism/page.tsx:242,249` `h-8 px-3` (32px) and `:211` `px-4 py-2` list buttons (36px, 19 on
the phone measurement), where `ui/Button` is 40px at that width. *Fix:* use `ui/Button
size="sm"` (`h-10 sm:h-8`), which is exactly the phone/desktop split the design wants.

**F29 — Unattributed `net::ERR_FAILED` subresource on 31 of 45 phone loads.**
No URL in the capture, no API error behind it, admin content rendered every time. Likely a
request the page cancels itself under touch emulation (react-query cancel on unmount, the
`useWebSocket` `/api/events` upgrade in `hooks/useWebSocket.ts:32-34`, or a lazy phone-only
asset). *Fix:* make the sweep log `requestfailed` URLs (one line in the harness); if it turns out
to be the websocket, expect it and ignore it explicitly instead of leaving a red console line on
the most-used viewport.

---

## 4. Top 10 fixes, most impact first

1. **Kill the React #418 hydration error at the edge** (Cloudflare hidden-link/bot injection) —
   F1. Nothing in `claoj-web` can fix or cause it; confirm with two `curl`s, then disable.
2. **`AdminShell.tsx:293-299` breadcrumb tap targets** (`min-h-10 inline-flex items-center
   py-2 -my-2` on the crumb links) — the single most repeated small target: 44 of 45 phone
   routes.
3. **`Table.tsx:90` `max-sm:py-3` + a row-link class**, so table rows are tappable on phones —
   fixes 60+ small targets per large list in one file.
4. **Make the three dead search boxes work** (`languages:77/88`, `licenses:60/72`,
   `navigation-bars:58/67`) — F2, one line each plus the deps.
5. **Confirm judge block/disable and contest disqualify** (`judges/page.tsx:277,286,296,305`,
   `judges/[id]/page.tsx:367,375,384,392`, `participations/page.tsx:170,180`) — F3/F4, the two
   destructive actions with no guard.
6. **A `ListSearch` wrapper with an `sr-only` label + one height/radius/font-size** — fixes F5
   (~20 unlabelled fields) and F9 (two implementations) across the panel.
7. **An `IconButton` and a `Checkbox` in `ui/`, both requiring a `label` and both ≥40px on
   phones** — fixes F6 (17 unnamed controls), F7 (chips/row buttons/auth-key/expander), F8
   (26 checkboxes) and removes the 15-site `p-2`-vs-`min-h-10` divergence.
8. **`ErrorState`/`EmptyState` + wire them into the 13 toast-only pages and `groups:156`** — F11;
   also add `setPage(1)` to the four filter handlers (F10).
9. **`mx-auto` on `AdminShell.tsx:292` and `lg:p-6`** — the desktop width problem (F15) and the
   115px filter fields at 1024 (F16) both disappear at the same cost of two class strings.
10. **Localise the last hardcoded strings** (`ProblemForm.tsx:272`, the three
    `clarifications/page.tsx` alerts, `editorial/page.tsx:231-232`) and replace date-fns
    (`clarifications/page.tsx:30,176`) — F13/F14, the only strings a vi admin cannot read in
    Vietnamese.
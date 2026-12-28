# Site Theme Schedule Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Admins schedule the built-in holiday themes (one-off or every year) or pick one by hand, on a page of their own.

**Architecture:** The `site_theme` row of `judge_miscconfig` holds JSON (mode, hand-picked theme, schedule). The Go API works out today's theme in Vietnam time, so `GET /api/site-theme` keeps its response and the web theme rendering does not change. A new page `/admin/site-theme` edits the row through two admin endpoints; every rule is checked on the server only.

**Tech Stack:** Go 1.25 (gin, gorm, testify), Next.js / React / TypeScript, React Query, next-intl, jest + Testing Library.

**Spec:** docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md

## Global Constraints

- Themes: `noel`, `tet`. `default` is the normal look: valid as the hand-picked theme, never in a schedule row.
- Days are `YYYY-MM-DD` strings in Vietnam time (`statsZone` in `claoj/api/v2/stats_timeline.go`), first and last day included. ISO days compare correctly as strings.
- No new dependency, no new table, no change to `layout.tsx` or `SeasonalEffects.tsx`.
- UI text goes through next-intl, in both `claoj-web/src/i18n/vi.json` and `en.json`. Vietnamese keeps all its diacritics.
- Work on branch `feat/site-theme-schedule` in this checkout. No worktree, no push, no commit on `main` (it auto-deploys). Leave the other untracked files in `docs/superpowers/` alone.
- Go tests need CGO, and this PC has no gcc. Run them in a throwaway container from Git Bash, written below as `gotest <args>`:

```bash
MSYS_NO_PATHCONV=1 docker run --rm -v D:/Coding/CLAOJ/OJ-v2:/src -v claoj-mcp-gomod:/go/pkg/mod -v claoj-mcp-gobuild:/root/.cache/go-build -e CGO_ENABLED=1 -w /src/claoj golang:1.25 go test <args>
```

## Review Focus

- **`PUT` without `schedule`:** refused with 400. It must not wipe the saved schedule. (Task 2)
- **Database error on the admin read:** 500, not an empty config that the next Save would write over the real one. (Task 2)
- **Mistyped year such as 0026:** refused, because browser date inputs allow it. Accepted years are 2000 to 2099. (Task 1)
- **Two rows with the same key** (the column is not unique): read and save use the same, lowest-id row. (Task 2)
- **Save refused:** the admin's unsaved rows stay on the page. (Task 3)

---

### Task 1: Schedule rules and today's theme

**Files:**
- Modify: `claoj/api/v2/site_theme.go`
- Test: `claoj/api/v2/site_theme_test.go`

**Interfaces:**
- Consumes: `statsZone`, `models.MiscConfig`, `db.DB`.
- Produces:

```go
type themeSchedule struct {
	Theme  string `json:"theme"`
	Start  string `json:"start"`
	End    string `json:"end"`
	Yearly bool   `json:"yearly"`
}
type siteThemeConfig struct {
	Mode     string          `json:"mode"`  // "schedule" or "manual"
	Theme    string          `json:"theme"` // used in manual mode
	Schedule []themeSchedule `json:"schedule"`
}
type siteThemeError struct { // a refused config; Rows are 1-based
	Code string // "invalid", "theme", "date", "order", "too_long", "overlap"
	Rows []int
}

func siteToday(now time.Time) string
func (s themeSchedule) occurrence(day string) (from, until string)
func schedulesOverlap(a, b themeSchedule) bool
func (c siteThemeConfig) validate() *siteThemeError
func (c siteThemeConfig) themeOn(day string) string
func parseSiteTheme(raw string) siteThemeConfig
func loadSiteTheme() (siteThemeConfig, error)
```

- [ ] **Step 1: Create the branch and commit the spec and this plan**

```bash
git switch -c feat/site-theme-schedule
git add docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md docs/superpowers/plans/2026-12-28-site-theme-schedule.md
git commit -m "docs: site theme schedule design and plan"
```

- [ ] **Step 2: Write the failing tests**

`TestSiteToday`: `2026-12-31T16:59:00Z` gives `2026-12-31`; `2026-12-31T17:00:00Z` gives `2027-01-01`.

`TestThemeOccurrence`, one table. `from`/`until` is the run holding `day`, or else the next one; both are empty when none is left:

| start | end | yearly | day | from | until |
|---|---|---|---|---|---|
| 2026-12-24 | 2026-12-24 | no | 2026-12-23 | 2026-12-24 | 2026-12-24 |
| 2026-12-24 | 2026-12-24 | no | 2026-12-24 | 2026-12-24 | 2026-12-24 |
| 2026-12-24 | 2026-12-24 | no | 2026-12-25 | | |
| 2026-12-20 | 2027-01-05 | yes | 2026-01-03 | 2026-12-20 | 2027-01-05 |
| 2026-12-20 | 2027-01-05 | yes | 2027-01-05 | 2026-12-20 | 2027-01-05 |
| 2026-12-20 | 2027-01-05 | yes | 2027-01-06 | 2027-12-20 | 2028-01-05 |
| 2026-12-20 | 2027-01-05 | yes | 2030-01-01 | 2029-12-20 | 2030-01-05 |
| 2028-02-25 | 2028-02-29 | yes | 2029-02-28 | 2029-02-25 | 2029-02-28 |
| 2028-02-29 | 2028-02-29 | yes | 2029-01-01 | 2032-02-29 | 2032-02-29 |

`TestSchedulesOverlap`, each pair checked in both orders (Y = yearly):

| a | b | overlap |
|---|---|---|
| 2026-12-20..2026-12-31 | 2026-12-31..2027-01-02 | yes |
| 2026-12-20..2026-12-31 | 2027-01-01..2027-01-02 | no |
| Y 2026-12-20..2026-12-31 | 2028-12-31..2029-01-02 | yes |
| Y 2026-12-20..2026-12-31 | 2025-12-20..2025-12-31 | no |
| Y 2026-12-20..2027-01-05 | Y 2027-01-05..2027-01-10 | yes |
| Y 2026-12-20..2027-01-05 | Y 2027-01-06..2027-01-10 | no |
| Y 2028-02-29..2028-02-29 | Y 2029-02-28..2029-03-01 | yes |

`TestSiteThemeValidate`: a valid config (yearly noel 2026-12-20..2026-12-31, tet 2027-01-30..2027-02-14) gives nil. Refused, with code and rows:

- mode `x` or hand-picked theme `halloween`: `invalid`, no rows
- row theme `default` or `halloween`: `theme`, `[1]`
- start `""`, `2026-02-30`, `0026-12-20` or `2100-01-01`: `date`, `[1]`
- end before start: `order`, `[1]`
- yearly 2026-12-20..2027-12-20: `too_long`, `[1]` (2026-12-20..2027-12-19 is valid, and so is the refused range when not yearly)
- rows 1 and 3 overlapping, row 2 clear: `overlap`, `[1, 3]`

`TestSiteThemeOn`: that valid config gives `noel` on 2026-12-31 and 2027-12-25, `default` on 2027-01-01, `tet` on 2027-02-14, `default` on 2028-02-14. With mode `manual` and theme `tet` it gives `tet` on 2026-12-31.

Extend `TestSiteTheme`. The legacy values already there keep their results. Add: `{"mode":"schedule"` (broken JSON) gives `default`; a config that fails `validate` gives `default`; a one-off `noel` row from yesterday to tomorrow (from `siteToday(time.Now())`) gives `noel`; the same row with mode `manual`, theme `default` gives `default`.

- [ ] **Step 3: Run them and see them fail**

Run: `gotest ./api/v2 -run 'SiteT|Theme|Schedules'`
Expected: build failure, `undefined: siteToday`.

- [ ] **Step 4: Implement**

The two algorithms the tests do not fully determine:

```go
// occurrence is the run of s that holds day, or else its next one. Both are
// empty when none is left.
func (s themeSchedule) occurrence(day string) (from, until string) {
	if !s.Yearly {
		if day > s.End {
			return "", ""
		}
		return s.Start, s.End
	}
	start, _ := time.Parse(time.DateOnly, s.Start)
	end, _ := time.Parse(time.DateOnly, s.End)
	year, _ := strconv.Atoi(day[:4])
	for shift := max(0, year-end.Year()); ; shift++ {
		// Without a 29 February, a start moves to 1 March and an end to the 28th.
		f := time.Date(start.Year()+shift, start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
		u := time.Date(end.Year()+shift, end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
		if u.Day() != end.Day() {
			u = u.AddDate(0, 0, -1)
		}
		from, until = f.Format(time.DateOnly), u.Format(time.DateOnly)
		if from <= until && day <= until {
			return from, until
		}
	}
}
```

`schedulesOverlap`: start at `day = max(a.Start, b.Start)` and stop 9 years later (the longest gap between two 29 Februaries is 8). Take both occurrences at `day`. An empty one means no overlap; `max(froms) <= min(untils)` means overlap; otherwise continue from the day after `min(untils)`.

The rest:
- `validate` checks mode and theme, then each row in order (theme, dates, order, too long), then the pairs. `too_long` applies to yearly rows whose end is not before `start.AddDate(1, 0, 0)`.
- `themeOn` returns the theme of the row whose occurrence on that day has `from <= day`.
- `parseSiteTheme` trims and lower-cases to recognise the old values `noel` and `tet` as manual mode. Anything unreadable or refused by `validate` becomes mode `schedule`, theme `default`. `Schedule` is never nil, so it encodes as `[]`.
- `loadSiteTheme` reads the lowest-id row (`Order("id").Limit(1).Find`). No row is not an error.
- `SiteTheme` answers `themeOn(siteToday(time.Now()))`, and `default` on a database error, as today.

- [ ] **Step 5: Run the tests and see them pass**

Run: `gotest ./api/v2 -run 'SiteT|Theme|Schedules'`
Expected: `ok`.

- [ ] **Step 6: Commit**

```bash
git add claoj/api/v2/site_theme.go claoj/api/v2/site_theme_test.go
git commit -m "feat(api): work out the site theme from a schedule"
```

---

### Task 2: Admin endpoints

**Files:**
- Modify: `claoj/api/v2/site_theme.go`, `claoj/api/router.go` (next to `/admin/name-styles`), `docs/openapi/openapi.yaml`
- Test: `claoj/api/router_site_theme_test.go` (create)

**Interfaces:**
- Consumes: Task 1's types and functions; `setupContributionAPI(t)` and its `call(user, method, path, body)` from `claoj/api/router_contribution_test.go`, with users `plain`, `view`, `change`.
- Produces: `AdminSiteThemeGet`, `AdminSiteThemeUpdate`, and this JSON:

```jsonc
// GET and PUT /api/admin/site-theme answer
{"mode": "schedule", "theme": "default", "today": "2026-12-28", "active": "noel",
 "schedule": [{"theme": "noel", "start": "2026-12-20", "end": "2026-12-31", "yearly": true,
               "from": "2026-12-20", "until": "2026-12-31"}]}   // from/until = occurrence(today)
// PUT body: mode, theme, schedule[{theme, start, end, yearly}]
// PUT 400
{"error": "schedule rows 1 and 3 share a day", "code": "overlap", "rows": [1, 3]}
```

- [ ] **Step 1: Write the failing tests**

- `TestSiteTheme_Permissions`: GET is 403 for `plain`, 200 for `view` and `change`. PUT with a valid body is 403 for `plain` and `view`, 200 for `change`.
- `TestSiteTheme_SaveAndRead`: with the row stored as `noel`, GET gives mode `manual`, theme `noel`, active `noel`, `schedule: []`. PUT mode `schedule` with one yearly noel row from today to today. The answer has active `noel` and `from` = `until` = `today`; a second GET equals it; the public `/api/site-theme` gives `noel`; the table still has one `site_theme` row.
- `TestSiteTheme_DuplicateRows`: with two `site_theme` rows, a PUT followed by a GET returns what was saved.
- `TestSiteTheme_RefusedSavesNothing`: the overlap body gives 400 with `code` `overlap` and `rows` `[1,2]`. A body without `schedule` and a body that is not JSON give 400. The stored value is unchanged after each.
- `TestSiteTheme_ReadErrorIs500`: drop `judge_miscconfig`; the admin GET gives 500 and the public GET gives 200 `default`.

- [ ] **Step 2: Run them and see them fail**

Run: `gotest ./api -run TestSiteTheme_`
Expected: FAIL with 404 on `/api/admin/site-theme`.

- [ ] **Step 3: Implement the handlers and routes**

- GET: `auth.RequireAnyPerm("judge.view_miscconfig", "judge.change_miscconfig")`. PUT: `auth.RequirePerm("judge.change_miscconfig")`.
- PUT: a nil `Schedule` is code `invalid`; an empty `Theme` becomes `default`; then `validate()`. Save the way `AdminNameStylesUpdate` does (`Assign(...).FirstOrCreate`, which picks the lowest id).
- The 400 body is `apiUserError(msg)` plus `code` and `rows` (`[]`, not null, when there are none).

- [ ] **Step 4: Update openapi**

Add GET and PUT `/api/admin/site-theme` after `/api/admin/name-styles`, tag `Admin-Config`, copying the security, permission and error blocks of `/api/admin/contribution-values`. Add a `SiteThemeConfig` schema for the answer, and list `code` and `rows` on the PUT's 400. In `/api/site-theme`, change the description: the server works the theme out from the `site_theme` config for today in Vietnam time, and an unreadable config or database error reads as `default`.

- [ ] **Step 5: Run the tests and see them pass**

Run: `gotest ./api ./api/v2`
Expected: `ok` for both, including `TestOpenAPIMatchesRoutes`.

- [ ] **Step 6: Commit**

```bash
git add claoj/api docs/openapi/openapi.yaml
git commit -m "feat(api): admin endpoints for the site theme schedule"
```

---

### Task 3: Admin page

**Files:**
- Create: `claoj-web/src/app/[locale]/admin/site-theme/page.tsx`
- Modify: `claoj-web/src/lib/adminApi.ts`, `claoj-web/src/lib/season.ts`, `claoj-web/src/app/[locale]/admin/AdminShell.tsx`, `claoj-web/src/i18n/vi.json`, `claoj-web/src/i18n/en.json`, and the holiday-theme comment in `claoj-web/src/app/[locale]/globals.css` (it names Misc Configs)
- Test: `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx` (create)

**Interfaces:**
- Consumes: Task 2's JSON.
- Produces: in `season.ts`, `export const SEASONS = ['noel', 'tet'] as const`, with `Season` derived from it. In `adminApi.ts`:

```ts
export type ThemeSchedule = { theme: Season; start: string; end: string; yearly: boolean };
export type SiteThemeInput = { mode: 'schedule' | 'manual'; theme: Season | 'default'; schedule: ThemeSchedule[] };
export type SiteThemeConfig = Omit<SiteThemeInput, 'schedule'> & {
    schedule: (ThemeSchedule & { from: string; until: string })[];
    active: Season | 'default';
    today: string;
};
export const adminSiteThemeApi: {
    get: () => Promise<AxiosResponse<SiteThemeConfig>>;
    save: (config: SiteThemeInput) => Promise<AxiosResponse<SiteThemeConfig>>;
};
```

- [ ] **Step 1: Write the failing tests**

Mock `next-intl`, `sonner` and `@/lib/adminApi` as `adminContributionValues.test.tsx` does. The fixture has today `2026-12-28`, active `noel`, a running yearly noel row, an upcoming tet row (2027-01-30 to 2027-02-14), and a past noel row with empty `from`/`until`.

- The three rows show `running`, `upcoming`, `past`. Editing a row's date changes its label to `unsaved`.
- The theme select is disabled in schedule mode. Choosing manual enables it and shows an alert naming the noel row, the nearest one; the rows stay editable.
- Add row, set theme and dates, tick yearly, delete the first row, Save: `save` is called with exactly the remaining rows, with no `from` or `until`, and the rows then show the labels from the answer.
- A tet row with yearly ticked shows `tetYearlyHint`. Save still calls `save`.
- A 400 with `{code: 'overlap', rows: [1, 3]}` toasts `error_overlap 1 3` and keeps the unsaved rows. An error without a code toasts `saveFailed`.
- A failed load shows the error state with a retry, and no Save button.

- [ ] **Step 2: Run them and see them fail**

Run: `cd claoj-web && npx jest src/__tests__/app/adminSiteTheme.test.tsx`
Expected: FAIL, cannot find module `admin/site-theme/page`.

- [ ] **Step 3: Add the text**

Under `Admin.siteTheme`, next to `contributionValues`:

| key | vi | en |
|---|---|---|
| title | Lịch theme | Theme schedule |
| description | Đặt ngày bật các theme theo chủ đề. Ngày tính theo giờ Việt Nam, gồm cả ngày cuối. Thay đổi hiện ra sau khoảng 1 phút, khi tải lại trang. | Set the days each holiday theme is on. Days are in Vietnam time and include the last day. Changes show after about a minute, on the next page load. |
| loading | Đang tải... | Loading... |
| loadFailed | Không tải được lịch theme. | Could not load the theme schedule. |
| modeLabel | Chế độ | Mode |
| modeSchedule | Theo lịch | Follow the schedule |
| modeManual | Giao diện | Always use |
| default | Mặc định | Default |
| noel | Noel | Christmas |
| tet | Tết | Tet |
| activeSchedule | Đang chạy: {theme} (theo lịch, đến hết {until}) | Now showing: {theme} (scheduled, through {until}) |
| activeManual | Đang chạy: {theme} (chọn tay) | Now showing: {theme} (set by hand) |
| activeDefault | Đang chạy: giao diện mặc định | Now showing: the default look |
| manualWarning | Khi chọn tay, lịch không chạy cho đến khi bạn chọn lại "Theo lịch". | While a look is set by hand, the schedule does not run until you choose "Follow the schedule" again. |
| manualSkips | Lịch bị bỏ qua gần nhất: {theme}, {from} – {until}. | Next schedule skipped: {theme}, {from} – {until}. |
| theme / start / end / yearly | Theme / Từ ngày / Đến ngày / Hằng năm | Theme / From / To / Every year |
| status | Trạng thái | Status |
| running / upcoming / past / unsaved | Đang chạy / Sắp tới / Đã qua / Chưa lưu | Running / Upcoming / Past / Not saved |
| empty | Chưa có lịch nào. | No schedules yet. |
| tetYearlyHint | Tết đổi ngày dương mỗi năm, nên hãy nhập riêng cho từng năm thay vì lặp hằng năm. | Tet falls on a different date each year, so add each year on its own instead of repeating it. |
| add / remove / save | Thêm lịch / Xóa lịch / Lưu | Add schedule / Delete schedule / Save |
| saved / saveFailed | Đã lưu lịch theme. / Không lưu được lịch theme. | Theme schedule saved. / Could not save the theme schedule. |
| error_invalid | Dữ liệu gửi lên không hợp lệ. | The submitted data is not valid. |
| error_theme | Dòng {row}: theme không hợp lệ. | Row {row}: unknown theme. |
| error_date | Dòng {row}: ngày không hợp lệ. | Row {row}: the date is not valid. |
| error_order | Dòng {row}: ngày cuối đứng trước ngày đầu. | Row {row}: the last day is before the first. |
| error_too_long | Dòng {row}: lịch hằng năm phải ngắn hơn một năm. | Row {row}: a yearly schedule must be shorter than a year. |
| error_overlap | Dòng {row} và dòng {other} trùng ngày. | Rows {row} and {other} share a day. |

Next to the menu key `nameStylesNav`: `siteThemeNav`, "Lịch theme" / "Theme schedule". In `Admin.miscConfigs.subtitle`, replace the sentence about `site_theme` with "Theme theo chủ đề: dùng trang Lịch theme." / "Holiday themes: use the Theme schedule page."

- [ ] **Step 4: Implement the page, API client and menu entry**

- Page and editor are split as in `admin/name-styles/page.tsx`: the editor owns the unsaved rows. The query uses `gcTime: 0`, so reopening the page never starts from an old copy.
- Two radio buttons (markup as in `admin/streak-freezes/page.tsx`); the theme `Select` sits beside the second one.
- The table has a row-number column, because error messages name rows. It scrolls sideways on phones. Each control has an `aria-label` with its column name and row number.
- Status: `past` when `from` is empty, `running` when `from <= today`, otherwise `upcoming`. Changing a row drops its `from` and `until`, which shows `unsaved`.
- The manual alert follows the radio button, before saving. `manualSkips` uses the row with the smallest `from`, and is left out when there is none.
- A new row is `noel`, today to today, not yearly. Dates in text use `formatShortDate`.
- After a save, put the answer in the query cache and reset the editor from it. On a 400 with `code`, toast `t('error_' + code, { row: rows[0], other: rows[1] })`. Any other error uses `apiErrorMessage(err, t('saveFailed'))`.
- Menu entry in `AdminShell.tsx` after `name-styles`: key `siteThemeNav`, icon `CalendarDays`, perm `judge.change_miscconfig`.

- [ ] **Step 5: Run the tests and checks**

Run from `claoj-web`, together:
- `npx jest src/__tests__/app/adminSiteTheme.test.tsx __tests__/components/SeasonalEffects.test.tsx`: PASS
- `npx tsc --noEmit`: no error in the changed files
- `npx eslint "src/app/[locale]/admin/site-theme" src/lib/adminApi.ts src/lib/season.ts`: no error
- `npm run i18n:check`: `i18n OK`
- `npm run i18n:usage` and `npm run ui:check`: both already fail on `main` (the second with 13 hits); no new line may name a file from this task

- [ ] **Step 6: Commit**

```bash
git add claoj-web/src
git commit -m "feat(web): admin page for the site theme schedule"
```

---

## Before merging (controller)

- [ ] `gotest ./...`, `npx jest` and `npm run build` in `claoj-web`, at the same time. Compare any failure with `main`.
- [ ] Run the stack as `docs/local-testing.md` says. Take screenshots of `/admin/site-theme` at 1280 px and 375 px, light and dark. Save a schedule for today and check that the home page has `data-season` within a minute; switch to manual default and check that it goes away.
- [ ] Whole-branch review, then report. Merging and pushing wait for the user, because `main` deploys.

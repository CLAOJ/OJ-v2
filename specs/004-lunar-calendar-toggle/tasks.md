---
description: "Tasks for the lunar calendar switch"
---

# Tasks: Lunar Calendar Switch for Theme Schedules

**Input**: `specs/004-lunar-calendar-toggle/`: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: required by the constitution (principle V).

**Format**: `[P]` = different files, nothing unfinished needed. `[US1]` = belongs to user story 1.

## Phase 1: Setup

- [X] T001 Run the Go site-theme tests, the admin page tests and `npm run ui:check` on the current `main`, and note what already fails or warns

## Phase 2: Foundational

**Every story needs this phase.**

- [X] T002 Test in `claoj/lunar/lunar_test.go`: each year's days add up to the next first day; the festival days of FR-007; the leap months of FR-008; Tết 2030 and 2053 a day before China; day 30 in a 29-day month; leap and regular month; both directions agree; years outside 2000–2099 are refused
- [X] T003 Add the calendar table of research.md §1 and both conversions in `claoj/lunar/lunar.go` (needs T002)

## Phase 3: User Story 1 - Schedule an occasion by its lunar date (P1) 🎯 MVP

**Goal**: rows hold lunar days and show the solar ones.

**Independent Test**: quickstart.md §1.

- [X] T004 [US1] Test in `claoj/api/v2/site_theme_test.go`: lunar runs, yearly and for one year, across the new year; days without a year; every refusal in data-model.md; the lunar suggested days; and the preview answer of contracts/api.md, with a refused row between good ones
- [X] T005 [US1] In `claoj/api/v2/site_theme.go`: rows with `lunar` and days without a year, one rule for both calendars in place of `lunarDays`, the new suggested days, `lunar_last_year`, and `AdminSiteThemePreview` (needs T003, T004)
- [X] T006 [US1] Mount `POST /api/admin/site-theme/preview` in `claoj/api/router.go` with the permission of the GET, and test its permissions and that it stores nothing in `claoj/api/router_site_theme_test.go` (needs T005)
- [X] T007 [P] [US1] Describe the route, the new fields and the codes in `docs/openapi/openapi.yaml`
- [X] T008 [P] [US1] Add `lunar`, `lunar_last_year` and `preview` to `claoj-web/src/lib/adminApi.ts`
- [X] T009 [US1] Add `claoj-web/src/app/[locale]/admin/site-theme/DayMonthField.tsx` (day, month and, if asked, year), and use it in `page.tsx` for lunar and yearly rows, with the solar days below lunar ones, a reason when they cannot be worked out, and no year anywhere for yearly rows (FR-022); test in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx` (needs T008)

## Phase 4: User Story 2 - Years with an extra month stay right (P1)

**Goal**: one run a year, around the regular month.

**Independent Test**: the runs of 2028, 2031 and 2033/2034.

- [X] T010 [US2] Test in `claoj/api/v2/site_theme_test.go`: the four acceptance scenarios of the story, and that each of the three festivals runs once in each of the 27 leap years
- [X] T011 [US2] Apply research.md §6 to the start of a run in `claoj/api/v2/site_theme.go` (needs T010)

## Phase 5: User Story 3 - Switch a row between the calendars (P2)

**Goal**: the switch converts, and starts right.

**Independent Test**: quickstart.md §2 and §3.

- [X] T012 [US3] Test in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx`: the switch and "every year" turn the days over with the server's answer; a refused or failed conversion keeps what was typed and says why; a lunar theme chosen in a new row turns the switch on; the warning of FR-006
- [X] T013 [US3] Add the switch column, both conversions and the warning to `claoj-web/src/app/[locale]/admin/site-theme/page.tsx`, with texts in `claoj-web/src/i18n/{en,vi}.json` (needs T009, T012)

## Phase 6: User Story 4 - Occasions may share days (P2)

**Goal**: the higher row shows, the admin decides which that is and sees clashes coming.

**Independent Test**: quickstart.md §4.

- [X] T014 [US4] Test in `claoj/api/v2/site_theme_test.go`: the first visible row shows, for everyone and for English users; clashes within 12 months with their days, none for later or refused rows; all suggested days together
- [X] T015 [US4] In `claoj/api/v2/site_theme.go`, take out `themeGivesWay`, `schedulesOverlap` and the code `overlap`, and work out clashes for the preview (needs T005, T014)
- [X] T016 [US4] Add the up and down buttons and the clash warning to `claoj-web/src/app/[locale]/admin/site-theme/page.tsx`, with texts in both languages; keep the focus on the row that moved; test both (needs T013)

## Phase 7: User Story 5 - Existing schedules carry on (P2)

**Goal**: nothing changes on the day of the release.

**Independent Test**: quickstart.md §5.

- [X] T017 [US5] Test in `claoj/api/v2/site_theme_test.go`: old yearly rows of the three themes keep their next run; a first run still to come is kept; other old rows stay; Tết and Giỗ Tổ move above Valentine's Day and 30/4; new rows are not touched
- [X] T018 [US5] Read rows without `lunar` as data-model.md says, in `claoj/api/v2/site_theme.go` (needs T015, T017)

## Phase 8: Polish

- [X] T019 [P] Remove the two notes that no longer hold from `docs/follow-ups.md`, and add the check against the state calendar
- [X] T020 Run the Go and web suites, `npm run i18n:check`, the type check and `npm run ui:check`
- [X] T021 Follow quickstart.md in the local stack
- [X] T022 Have the efficiency reviewer approve the change, then commit

## Dependencies

Phase 2 → US1 → US2 and US3 → US4 → US5 → Polish. US2 only touches the API, so it can go beside US3.

**In parallel**: T007 and T008 with the API work; T019 at any time.

**MVP**: US1 with US2. Do not release it without US5: saved lunar rows would repeat on solar dates.

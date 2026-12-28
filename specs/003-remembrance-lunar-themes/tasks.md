---
description: "Tasks for the 27/7, Giỗ Tổ and Trung Thu themes"
---

# Tasks: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

**Input**: `specs/003-remembrance-lunar-themes/`: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: required by the constitution (principle V). Write each test first and see it fail.

**Format**: `[P]` = can run beside other `[P]` tasks of the same group (different files, nothing unfinished needed). `[US1]` = belongs to user story 1.

## Phase 1: Setup

- [X] T001 Run `scripts/dev.sh test` on the current `main` and note what already fails or warns, including the `npm run ui:check` hits in `claoj-web/`, so that nothing is added

## Phase 2: Foundational

**Every story needs this phase.**

- [X] T002 Add `hung-kings`, `martyrs-day` and `mid-autumn` to `seasonalThemes` in `claoj/api/v2/site_theme.go`, in the calendar order and with the first runs of data-model.md; extend `TestSuggestedThemes` in `claoj/api/v2/site_theme_test.go` with days in and around each
- [X] T003 [P] Add the three names to every list of themes in `docs/openapi/openapi.yaml`

## Phase 3: User Story 1 - The site marks the three occasions (P1) 🎯 MVP

**Goal**: three looks that an admin can turn on by hand.

**Independent Test**: choose each by hand and open `/` and a problem page, on a computer and a phone, light and dark.

- [X] T004 [P] [US1] Draw `lac-bird.svg`, `leaf.svg`, `candle-lotus.svg`, `star-lantern.svg` and `mooncake.svg` in `claoj-web/public/static/seasonal/` as research.md §8 describes, readable at 10–22 px on white and on dark; the lantern must not pass for the star of 2/9 (FR-004)
- [X] T005 [P] [US1] Test in `claoj-web/__tests__/components/SeasonalEffects.test.tsx`: with `martyrs-day` nothing falls, the button goes theme → normal look → theme, its label names the right next step before and after hydration, and a saved `still` or `none` is untouched until a click; with `mid-autumn` three steps
- [X] T006 [US1] Add the three looks to `SEASONS` in `claoj-web/src/lib/season.ts`, `martyrs-day` with `falling: []`, and put the whole table in calendar order (needs T004)
- [X] T007 [US1] Add the colours of the three themes, light and dark, to `claoj-web/src/app/[locale]/globals.css`; the existing tests check `navColor` and a contrast of 4.5:1 (needs T006)
- [X] T008 [US1] Make `useSeasonalEffects` in `claoj-web/src/hooks/useSeasonalEffects.ts` take the theme and use two steps when nothing falls; pass it from `claoj-web/src/components/providers/SeasonalEffects.tsx`, which renders nothing for an empty list, and `claoj-web/src/components/navbar/EffectsToggle.tsx` (needs T005, T006)
- [X] T009 [US1] Add the three names of FR-014 to `Admin.siteTheme.names` in `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`, and check in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx` that the preview of `martyrs-day` has no falling pictures
- [ ] T010 [US1] Follow quickstart.md §1, and show the project owner the four green navbars without names (SC-005)

**Checkpoint**: the looks work by hand. Do not release this alone: until T013, a yearly Giỗ Tổ or Trung Thu would repeat on its solar dates.

## Phase 4: User Story 2 - Lunar occasions follow the calendar (P2)

**Goal**: schedule once, right every year.

**Independent Test**: compare the runs of both themes with the table in FR-009.

- [X] T011 [P] [US2] Test in `claoj/api/v2/site_theme_test.go`: the festival days of all 14 years as in FR-009; the runs of 2027 and 2028; nothing after 2040; a yearly row without its festival day or more than 30 days from it gives `lunar` with its row; the same row not yearly is accepted; Tết still gives `tet`
- [X] T012 [P] [US2] Test in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx`: a `lunar` refusal names the row and the festival and keeps the rows; the lunar hint shows for each of the three lunar themes
- [X] T013 [US2] Turn `tetDays`, `lunar`, `tetIndex` and `lunarOccurrence` in `claoj/api/v2/site_theme.go` into one rule over a table of days per lunar theme, and add the code `lunar` with its message (needs T011)
- [X] T014 [US2] In `claoj-web/src/app/[locale]/admin/site-theme/page.tsx`, pass the festival's name to the refusal text and show one hint for all lunar rows ("its dates are known up to 2040"); texts in `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json` (needs T012)
- [X] T015 [P] [US2] Describe `lunar` and the lunar rows in `docs/openapi/openapi.yaml`, and extend the note about 2040 in `docs/follow-ups.md` to all three festivals

## Phase 5: User Story 3 - An admin schedules the new themes (P2)

**Goal**: all fourteen in one schedule.

**Independent Test**: add all fourteen with "Schedule" and save.

- [X] T016 [P] [US3] Test in `claoj/api/v2/site_theme_test.go`: all suggested days together are valid; on 26, 27 and 28/4/2034 `hung-kings` shows and from 29/4 to 1/5 `reunification`, whatever the order of the rows; Trung Thu from 6 days before is refused against 2/9; Giỗ Tổ against any theme but 30/4 is refused
- [X] T017 [US3] Replace `tetOverValentine` in `claoj/api/v2/site_theme.go` with the table `themeGivesWay`, read by both `validate` and `themeOn` (needs T013, T016)
- [X] T018 [US3] Show a hint in `claoj-web/src/app/[locale]/admin/site-theme/page.tsx` when Giỗ Tổ and 30/4 are both in the schedule, with texts in `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`; test it, and the calendar order of previews and lists, in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx`
- [X] T019 [US3] Update the overlap rule in `docs/openapi/openapi.yaml` and follow quickstart.md §2

**Checkpoint**: the three themes can be released, for everyone.

## Phase 6: User Story 4 - English users see the occasions that suit them (P2)

**Goal**: a switch per theme for the admin, an option for the user.

**Independent Test**: the table in quickstart.md §3.

**The admin's switches**

- [X] T020 [P] [US4] Test in `claoj/api/v2/site_theme_test.go`: `english_theme` by schedule and by hand, a hidden Tết that does not hide Valentine's Day, a missing list (five themes) against an empty one (none), an unknown name (`invalid`); and in `claoj/api/router_site_theme_test.go` that saving without `english` keeps the stored list
- [X] T021 [US4] Add `english` to `siteThemeConfig` in `claoj/api/v2/site_theme.go`: "Each must be a known theme, else `invalid`. Stored without repeats, in calendar order. Missing: `valentine`, `women-day`, `birthday`, `halloween`, `noel`. Empty: none."; let `themeOn` answer for both kinds of visitor; add `english_theme` to `SiteTheme` and `english` to the admin answers (needs T017, T020)
- [X] T022 [US4] Add "Show to English users" with a checkbox per theme above the Save button in `claoj-web/src/app/[locale]/admin/site-theme/page.tsx`, and a note next to "Always use" when the chosen theme is off for them; add `english` to `claoj-web/src/lib/adminApi.ts` and the texts to `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`; test showing, saving and the note in `claoj-web/src/__tests__/app/adminSiteTheme.test.tsx` (needs T021)

**The user's option**

- [X] T023 [P] [US4] Test in `claoj/api/v2/user_preference_test.go`, with different values for the two user ids: off without a row; `PATCH` turns it on and off; another field alone leaves it; a refused field saves nothing; `GET /user/me` sets the cookie, clears it, and sends no header when it is up to date
- [X] T024 [US4] Create `UserPreference` in `claoj/models/user_preference.go`: `profile_id` "PK, not auto-increment; `judge_profile.id`, not `auth_user.id`", `vietnamese_occasions` "TINYINT(1), not null, default 0"; list it in `claoj/models/v2_owned.go` and describe it in `docs/database.md` (also its list of v2-owned tables)
- [X] T025 [US4] Write the read, the upsert and the cookie sync in `claoj/api/v2/user_preference.go`, with the cookie `vn_occasions` (`httpOnly`, `SameSite=Lax`, one year, `Secure` like the session cookies) in `claoj/cookie/cookie.go`; use them in `claoj/api/v2/me.go` and `claoj/api/v2/profile.go`, saving the option and the profile in one transaction (needs T023, T024)
- [X] T026 [P] [US4] Add `vietnamese_occasions` to the profile part of the data export in `claoj/jobs/export.go`, with a test beside the existing export tests (needs T024)
- [X] T027 [US4] Add the option to `claoj-web/src/components/settings/PreferencesSection.tsx` as a labelled checkbox saved with the Save button, with a line that it only matters in English; texts in `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`; after saving, read `/user/me` again through `useAuth().refresh`; a failed save keeps the choice in the form, as for the other fields; test in `claoj-web/__tests__/components/PreferencesSection.test.tsx` (needs T025)

**The right look on the page**

- [X] T028 [US4] Add the option to the page cache key in `scripts/v2-nginx/v2.conf`: a `map` over `$v2_logged_in` and the cookie that gives only 0 or 1, always 0 for guests; run `nginx -t` (quickstart.md §4)
- [X] T029 [US4] In `claoj-web/src/app/[locale]/layout.tsx`, keep both themes in the one-minute copy and choose by language, session and cookie, in `RootLayout` and `generateViewport` alike; fall back to `theme` while an older API sends no `english_theme`. Put the choice in a function in `claoj-web/src/lib/season.ts` and test it in `claoj-web/__tests__/lib/season.test.ts` (needs T021, T025)
- [X] T030 [US4] Create `claoj-web/src/components/providers/OccasionSync.tsx`, mounted by the layout only in English and when the two themes differ: once the user is known, refresh the layout if their option is not the one the page was rendered with; test in `claoj-web/__tests__/components/OccasionSync.test.tsx` login, logout, a changed option, and no second refresh when the cookie is refused; add the option to `User` in `claoj-web/src/types/index.ts` (needs T029)
- [X] T031 [P] [US4] Describe the new fields in `docs/openapi/openapi.yaml`, and the cookie, the cache key and the release order (nginx before the web app) in `docs/deployment.md` §10.1
- [X] T032 [US4] Follow quickstart.md §3 and §4 in a browser, with nginx in front for §4

## Phase 7: Polish

- [X] T033 Save the option on the local MariaDB, twice at the same moment for a user without a row, and check that one row is left; check that `user_preference` is created by `scripts/dev.sh restart`
- [X] T034 [P] Add a line at the top of `specs/002-occasion-themes/spec.md` that English users no longer see every theme, with a link to this spec
- [X] T035 Run `scripts/dev.sh test` and compare with T001
- [X] T036 Get the approval of the efficiency reviewer and a review by someone who did not write the change, and fix what they find, before committing to local `main`; do not push

## Dependencies

- T001 and T002 before everything.
- US1 needs only phase 2. US2 needs only phase 2 for its API part; its page texts use the names of T009.
- US3 needs US2 (T013) and US1. US4 needs T017 for the choice among two themes.
- Tasks that touch `site_theme.go`, `site-theme/page.tsx`, the i18n files or `openapi.yaml` run one after another, across stories too.
- T036 comes last.

## Parallel examples

- US1: T004 and T005. US2: T011 and T012. US4: T020 and T023; T028 beside T027.

## Implementation strategy

MVP to look at: phases 2 and 3, turned on by hand in the local stack. First release: through phase 5,
which shows the themes to everyone. Then US4; or everything at once, so that English users never see
the new Vietnamese occasions unasked. Before US4 is released, the new nginx file must be on the host.

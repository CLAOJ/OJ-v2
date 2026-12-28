---
description: "Tasks for occasion themes"
---

# Tasks: Occasion Themes

**Input**: `specs/002-occasion-themes/`: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: required by the constitution (principle V).

**Format**: `[P]` = can run beside other `[P]` tasks of the same group (different files, nothing unfinished needed). `[US1]` = belongs to user story 1.

> **Merged with the theme schedule (2026-12-28).** The tasks below are the record of what was built
> before the merge. T011 to T014, T016 and T018 to T020 name an admin page, routes and settings that the
> [theme schedule](../../docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md) has replaced.

**State**: much of this was built before the tasks were written. A task is ticked only where the work exists and its check was run.

## Phase 1: Setup

- [X] T001 Note the baseline of `npm run ui:check` in `claoj-web/` (known: 13 hits) so that no hit is added

## Phase 2: Foundational

**Every story needs this phase.**

- [X] T002 [P] Replace the Noel and Tết special cases in `claoj-web/src/lib/season.ts` with one table `SEASONS`: navbar colour, falling pictures, whether they stay upright, logo decorations; `toSeason` returns null for a key it does not know
- [X] T003 [P] In `claoj-web/src/app/[locale]/globals.css`, add the shared `[data-season]` rules (light, dark, navbar, trim) that derive neutrals from `--tint`, and let every theme, Noel and Tết included, set all `--nav-*` variables, so that a preview inside a themed page keeps its own colours
- [X] T004 Read the table in `claoj-web/src/components/navbar/Logo.tsx`, `claoj-web/src/components/navbar/EffectsToggle.tsx`, `claoj-web/src/components/providers/SeasonalEffects.tsx` and `claoj-web/src/app/[locale]/layout.tsx` (needs T002)

## Phase 3: User Story 1 - The site dresses up for an occasion (P1) 🎯 MVP

**Goal**: ten looks.

**Independent Test**: show each theme and open `/` and a problem page, on a computer and a phone, light and dark.

- [X] T005 [P] [US1] In `claoj-web/__tests__/components/SeasonalEffects.test.tsx`, test for every theme that its pictures exist and that `navColor` is the navbar colour in `globals.css`
- [X] T006 [P] [US1] Draw the pictures of the eight new themes in `claoj-web/public/static/seasonal/`, readable at 10–22 px on white and on dark
- [X] T007 [US1] Add the eight themes of FR-001 to `claoj-web/src/lib/season.ts` and `claoj-web/src/app/[locale]/globals.css` (needs T003)
- [X] T008 [US1] Give 30/4 its final look (FR-004): red navbar, blue `--primary`, yellow `--accent`, `mtgpmnvn-flag.svg` on the logo, only `dove` falling
- [X] T009 [US1] Look at every theme on the real home page in light and dark mode, and at 30/4 from 320 to 1920 px

## Phase 4: User Story 2 - An admin turns a theme on or off (P1)

**Goal**: one page with a switch per theme.

**Independent Test**: turn a theme on, see it as a guest, turn it off.

- [X] T010 [P] [US2] Move the save of one `judge_miscconfig` key out of `claoj/contribution/values.go` into `Set` in `claoj/service/miscconfig/set.go`: lock the rows, update all of them, create one if there is none
- [X] T011 [P] [US2] Test in `claoj/api/v2/site_theme_test.go`: values of `site_theme`, a damaged schedule, reading and saving, every refusal of contracts/api.md stores nothing, saving twice keeps two rows
- [X] T012 [US2] Implement `loadThemeSettings`, `SiteTheme`, `AdminSiteThemesGet` and `AdminSiteThemesUpdate` in `claoj/api/v2/site_theme.go` (needs T010)
- [X] T013 [US2] Mount `GET` and `PUT /admin/site-themes` in `claoj/api/router.go` (read: `judge.view_miscconfig` or `judge.change_miscconfig`; save: `judge.change_miscconfig`) and describe them in `docs/openapi/openapi.yaml`
- [X] T014 [US2] Test in `claoj/api/router_site_theme_test.go`, through the whole router: 401 for guests, 403 for staff without the permission and for a reader who saves, 200 for each permission, and the audit log entry of a save
- [X] T015 [P] [US2] Test the page in `claoj-web/src/__tests__/app/adminSiteThemes.test.tsx`: what is showing, on and off, an unknown theme is left out
- [X] T016 [US2] Build `claoj-web/src/app/[locale]/admin/site-themes/page.tsx` with a preview, the "show now" switch, loading and failed states; add `adminSiteThemeApi` to `claoj-web/src/lib/adminApi.ts`, the menu entry to `claoj-web/src/app/[locale]/admin/AdminShell.tsx` and the texts to `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`

## Phase 5: User Story 3 - Themes that show by themselves (P2)

**Goal**: days once, every year.

**Independent Test**: days with today in them, then without.

- [X] T017 [P] [US3] Test in `claoj/api/v2/site_theme_test.go`: first and last second of a range in Vietnam, New Year, Tết of 2027, 2030 and from the year before, by hand wins, overlaps that happen only in 2034
- [X] T018 [US3] Implement the days in `claoj/api/v2/site_theme.go`: "month × 100 + day, a day that exists (29 February does); both included; `from` > `to` runs over New Year"; for `tet` "days from the first day of the lunar year: `from` −30 to 0, `to` 0 to 30"; no day of 2027–2040 may belong to two themes with `auto` on
- [X] T019 [P] [US3] Test the days in `claoj-web/src/__tests__/app/adminSiteThemes.test.tsx`: a shorter month, Tết, a refused overlap keeps what was picked
- [X] T020 [US3] Add the day pickers, the Tết fields with the next dates, and the "show by itself" switch to `claoj-web/src/app/[locale]/admin/site-themes/page.tsx`

## Phase 6: Polish

- [X] T021 [P] Point the Misc Configs text in `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json` to the new page
- [X] T022 Run the API against a copy of the local MariaDB and check reading, two first saves at once, a refused save and the permissions
- [X] T023 Run `scripts/dev.sh test` and follow quickstart.md in the local stack after `scripts/dev.sh restart`
- [X] T024 Get the efficiency review and a review by someone who did not write the change, and fix what they find, before committing

## Dependencies

- Phase 2 before everything. US1 needs nothing else.
- US2 needs US1 only for more than two themes to choose from. US3 needs the page and routes of US2.
- T014 and T023 are independent of each other; T024 comes last.

## Parallel examples

- US1: T005 and T006. US2: T010, T011 and T015. US3: T017 and T019.

## Implementation strategy

MVP: phases 2 and 3, with a theme set as before in Misc Configs. Then US2, then US3; each can be released alone.

## Phase 7: Convergence

- [X] T025 Raise the four colour pairs below 4.5:1 in `claoj-web/src/app/[locale]/globals.css` (22/6: navbar accent on hover; Noel dark: accent on muted and secondary) and test the contrast of every theme in `claoj-web/__tests__/components/SeasonalEffects.test.tsx` per FR-002, SC-004 (partial)
- [X] T026 Note in `docs/follow-ups.md` that the Tết dates in `claoj/api/v2/site_theme.go` end in 2040 per Constitution: workflow 6 (missing)

## Phase 8: Valentine's Day

- [X] T027 [US1] Add the `valentine` look (chocolate and pink) to `claoj-web/src/lib/season.ts` and `claoj-web/src/app/[locale]/globals.css`, with `choco-heart`, `bonbon` and `pink-heart` in `claoj-web/public/static/seasonal/`
- [X] T028 [US3] Let Tết show on days it shares with Valentine's Day in `claoj/api/v2/site_theme.go`, still refuse every other pair, test both, and say so on the theme's card

## Phase 9: A visitor's own choice

- [X] T029 [US1] Let `claoj-web/src/components/navbar/EffectsToggle.tsx` step through full theme, nothing falling and no theme (FR-006), kept by `claoj-web/src/hooks/useSeasonalEffects.ts`, applied by `claoj-web/src/components/providers/SeasonalEffects.tsx` and, before the first paint, by a script in `claoj-web/src/app/[locale]/layout.tsx`
- [X] T030 [US1] Test the steps, the choice saved by an older version, reduced motion and the script in `claoj-web/__tests__/components/SeasonalEffects.test.tsx`

# Implementation Plan: Lunar Calendar Switch for Theme Schedules

**Branch**: `main` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/004-lunar-calendar-toggle/spec.md`

## Summary

Each schedule row gets a "Use lunar calendar" switch, yearly rows show no year, and rows may share days, with
the higher one showing. The API gets a checked table of the Vietnamese lunar calendar for 2000–2099 and one
new route that works out unsaved rows for the page. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, TanStack Query, next-intl. Nothing new.

**Storage**: the existing `site_theme` row in `judge_miscconfig`; no SQL

**Testing**: `go test`, Jest, the local stack at 320–1920 px

**Target Platform**: Linux containers behind nginx; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: the public theme route stays one small query and no longer compares rows with each other

**Constraints**: days in Vietnam time; several API replicas; no outside service

**Scale/Scope**: a few dozen rows, 1 new route, 1 new Go package

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Not applicable: no table changes. |
| II. Two user ids | Not applicable: no user data. |
| III. Server decides access | Complies: the new route needs the same permission as reading the schedule. |
| IV. One rule, one place | Complies: all date rules are in the API; the page asks. `lunarDays` and `themeGivesWay` are replaced, not doubled. |
| V. Tests | Complies: see tasks. No model or SQL changes, so MariaDB adds nothing. |
| VI. API contract | Complies: `openapi.yaml` is updated. Admin rows gain a field and yearly days may lack a year; the only reader is the admin page, released together, and old requests keep working. |
| VII. Languages, phones | Complies: `en.json` and `vi.json`; controls of 40 px and 16 px text on phones. |

## Release order

Push `main`; no SQL and no nginx change. While web and API are of different versions, the admin page may refuse
to save for a few minutes; visitors notice nothing. After an admin saves lunar rows, an API rolled back to the
old version cannot read the schedule and shows the normal look; note the schedule before a rollback.

## Project Structure

### Documentation (this feature)

```text
specs/004-lunar-calendar-toggle/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md, tasks.md
├── contracts/api.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
claoj/
├── lunar/lunar.go, lunar_test.go         # new: the calendar table and both conversions
├── api/v2/site_theme.go, site_theme_test.go
├── api/router.go, router_site_theme_test.go
claoj-web/
├── src/lib/adminApi.ts
├── src/app/[locale]/admin/site-theme/page.tsx
├── src/app/[locale]/admin/site-theme/DayMonthField.tsx   # new
├── src/__tests__/app/adminSiteTheme.test.tsx
└── src/i18n/{en,vi}.json
docs/openapi/openapi.yaml, docs/follow-ups.md
```

**Structure Decision**: the existing layout. The calendar is its own package because it knows nothing of themes.

## Complexity Tracking

None.

# Implementation Plan: Occasion Themes

**Branch**: `acsfid/occasion-themes` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-occasion-themes/spec.md`

## Summary

Extends the Noel and Tết themes already in the site. The API decides which theme shows now, from two
rows in `judge_miscconfig`: the theme turned on by hand, and the yearly days of each theme. The web
app has the looks: a table of pictures and one block of colour tokens per theme. A new admin page
edits both rows through one read and one save route. There is no schema change. Reasons are in
[research.md](research.md).

A first implementation was written on this branch before this plan. The plan describes that design;
`/speckit-converge` lists what is still missing.

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, TanStack Query, next-intl, next-themes. Nothing new.

**Storage**: MariaDB, two rows in `judge_miscconfig`

**Testing**: `go test` on SQLite, the shared save helper on MariaDB, Jest, a browser at 320–1920 px

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: the public route stays one small query; each web worker asks at most once a minute

**Constraints**: several API replicas; days in Vietnam time; no colour flash on first paint, also for a visitor who chose the normal look

**Scale/Scope**: 11 themes, 22 new pictures, 1 new admin page, 2 new routes

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: no table or column is added. |
| II. Two user ids | Not applicable: no user is stored. |
| III. Server decides access | Complies: reading needs `judge.view_miscconfig` or `judge.change_miscconfig`, saving needs the latter; checked in the router. The public route returns only the theme's name. |
| IV. One rule, one place | Complies: only `themeSettings.showing` decides what shows. The save helper `miscconfig.Set` is taken out of `contribution.SaveValues` and used by both. |
| V. Tests | Complies: dates, overlaps, damaged rows, saving, permissions, page. The save helper runs against MariaDB through the contribution lock tests. |
| VI. API contract | Complies: `GET /api/site-theme` keeps its shape; the new routes are in `openapi.yaml`. |
| VII. Languages, phones | Complies: `en.json` and `vi.json`; colours are theme tokens; the page is checked at 390 px. |
| Several replicas | Complies: nothing is kept in memory; the date is read on each request. |

## Project Structure

### Documentation (this feature)

```text
specs/002-occasion-themes/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
└── tasks.md              # made by /speckit-tasks
```

### Source Code (repository root)

```text
claoj/
├── api/v2/site_theme.go              # themes, days, Tết dates, public and admin handlers
├── api/v2/site_theme_test.go
├── api/router.go                     # 2 admin routes
├── api/router_site_theme_test.go     # new: permissions and audit log through the whole router
├── service/miscconfig/set.go         # new: save one key; also used by contribution/values.go
└── contribution/values.go

claoj-web/
├── public/static/seasonal/*.svg      # pictures
├── src/lib/season.ts                 # SEASONS: pictures and navbar colour of each theme
├── src/lib/adminApi.ts               # adminSiteThemeApi
├── src/app/[locale]/globals.css      # [data-season] colour tokens
├── src/app/[locale]/layout.tsx       # puts the theme into the first HTML
├── src/app/[locale]/admin/site-themes/page.tsx   # new
├── src/app/[locale]/admin/AdminShell.tsx         # menu entry
├── src/components/navbar/{Logo,EffectsToggle}.tsx
├── src/components/providers/SeasonalEffects.tsx
├── src/hooks/useSeasonalEffects.ts   # the visitor's choice
├── src/i18n/{en,vi}.json
├── __tests__/components/SeasonalEffects.test.tsx
└── src/__tests__/app/adminSiteThemes.test.tsx    # new

docs/openapi/openapi.yaml
```

**Structure Decision**: the existing API and web layout. The backend part stays one file, because
the rules are small and used only by these handlers.

## Complexity Tracking

None.

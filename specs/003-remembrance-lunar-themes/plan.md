# Implementation Plan: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

**Branch**: `main` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-remembrance-lunar-themes/spec.md`

## Summary

Adds three looks to the eleven of [002-occasion-themes](../002-occasion-themes/plan.md), lets Giỗ Tổ
and Trung Thu follow the lunar calendar as Tết does, and hides the Vietnamese occasions from people
who use the site in English unless they ask for them.

The API keeps deciding which theme shows. It now gives two answers, one for everyone and one for
English users without the option. The web server picks one from the page's language and a small
cookie, so the first HTML is already right. The option itself is stored per account in a new v2-owned
table. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, TanStack Query, next-intl. Nothing new.

**Storage**: MariaDB: the existing `site_theme` row in `judge_miscconfig`, one new v2-owned table `user_preference`

**Testing**: `go test` on SQLite, the new table's save also on MariaDB, Jest, a browser at 320–1920 px, `nginx -t` and two requests through nginx

**Target Platform**: Linux containers behind nginx; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: the public theme route stays one small query; each web worker still asks at most once a minute; `GET /user/me` gains one lookup by primary key

**Constraints**: page HTML is cached and shared between signed-in visitors; several API replicas; days in Vietnam time; right look in the first HTML

**Scale/Scope**: 3 themes, 5 new pictures, 1 new table, no new route, 1 nginx change

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: no Django-era table changes. `user_preference` is a model in `V2OwnedModels`, created at boot, and goes into `docs/database.md`. |
| II. Two user ids | Complies: `user_preference.profile_id` holds `judge_profile.id`, said in a comment; tests use different values for the two ids. |
| III. Server decides access | Complies: theme routes keep their permissions; the option is read and written only for the caller. The cookie only picks a look and grants nothing. |
| IV. One rule, one place | Complies: `siteThemeConfig.themeOn` alone decides what shows, for both answers. One table `themeGivesWay` serves both the choice and the overlap check. The Tết code becomes the code for all lunar themes. |
| V. Tests | Complies: see tasks; the preference is saved on MariaDB too. |
| VI. API contract | Complies: fields are only added; error code `tet` stays, `lunar` is new. `openapi.yaml` is updated; `claoj-mcp` can take the new spec whenever it next syncs. |
| VII. Languages, phones | Complies: `en.json` and `vi.json`; theme tokens; checked at 320 and 390 px. |
| Several replicas | Complies: nothing in memory beyond the web worker's one-minute copy. |
| Public pages are cached | Complies: the option becomes part of the page cache key, so a cached page is only given to visitors with the same option. |

## Release order

1. Copy `scripts/v2-nginx/v2.conf` to the host and reload nginx (`docs/deployment.md` §10.1). Alone it
   changes nothing. **It must come before the web app**: without it, signed-in English users with
   different options would get each other's cached look for up to 15 seconds.
2. Push `main`. The API creates `user_preference` at boot.
3. No SQL to run. Themes show only when an admin schedules them.

If only the API is rolled back after an admin saved one of the new themes, the old version refuses the
stored schedule and shows the normal look. Remove those rows first.

## Project Structure

### Documentation (this feature)

```text
specs/003-remembrance-lunar-themes/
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
├── api/v2/site_theme.go              # 3 themes, lunar tables, who gives way, the English answer
├── api/v2/site_theme_test.go
├── api/router_site_theme_test.go
├── api/v2/user_preference.go         # new: read, save, and the cookie
├── api/v2/user_preference_test.go    # new
├── api/v2/me.go, profile.go          # the option in GET and PATCH /user/me
├── cookie/cookie.go                  # the cookie's name and setter
├── models/user_preference.go         # new
├── models/v2_owned.go
└── jobs/export.go                    # the option in the user's data export

claoj-web/
├── public/static/seasonal/{lac-bird,leaf,candle-lotus,star-lantern,mooncake}.svg   # new
├── src/lib/season.ts                 # 3 looks, calendar order
├── src/lib/adminApi.ts               # `english`
├── src/types/index.ts                # the option on User.profile
├── src/hooks/useSeasonalEffects.ts   # two steps for a theme with nothing falling
├── src/components/navbar/EffectsToggle.tsx
├── src/components/providers/SeasonalEffects.tsx
├── src/components/providers/OccasionSync.tsx     # new
├── src/components/settings/PreferencesSection.tsx
├── src/app/[locale]/globals.css, layout.tsx
├── src/app/[locale]/admin/site-theme/page.tsx
└── src/i18n/{en,vi}.json

scripts/v2-nginx/v2.conf
docs/{database,deployment,follow-ups}.md, docs/openapi/openapi.yaml
```

**Structure Decision**: the existing API and web layout. The theme rules stay in one file; the account
option gets its own, because it is not about the schedule.

## Complexity Tracking

None.

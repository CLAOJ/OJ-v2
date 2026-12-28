# Data Model: Occasion Themes

> **Merged with the theme schedule (2026-12-28).** The looks, pictures and visitor choice are as
> described here. The admin page, its API and the stored settings are those of
> `docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md`.

No table changes. Two rows of `judge_miscconfig` (`key` is not unique; the first row by id counts,
and saving writes to all of them).

## Theme on by hand: key `site_theme`

| Value | Meaning |
|---|---|
| a theme key | that theme shows, whatever the date |
| anything else, or no row | none; saved as `default` |

Read without regard to case and surrounding spaces.

## Days: key `site_theme_schedule`

A JSON object, theme key → days:

| Field | Type | Rule |
|---|---|---|
| `auto` | boolean | shows by itself on these days |
| `from`, `to` | integer | month × 100 + day, a day that exists (29 February does); both included; `from` > `to` runs over New Year |
| `from`, `to` of `tet` | integer | days from the first day of the lunar year: `from` −30 to 0, `to` 0 to 30 |

- A missing or invalid entry reads as the suggested days with `auto` off.
- On saving, all eleven themes are required, and no day of 2027–2040 may belong to two themes with
  `auto` on, except `tet` and `valentine`.

## Theme keys

`tet`, `valentine`, `women-day`, `reunification`, `birthday`, `independence`, `vn-women-day`, `halloween`,
`teacher-day`, `culture-day`, `noel`. The list is in `seasonThemes` (API) and `SEASONS` (web). A key
the web app does not know shows the normal look.

## What shows

1. The theme on by hand.
2. Else the theme with `auto` whose days include today in Vietnam; `tet` before `valentine`.
3. Else none (`default`).

## In the visitor's browser

`localStorage['claoj:seasonal-effects']`:

| Value | What the visitor sees |
|---|---|
| `full`, anything else, or unset | the whole theme |
| `still`, or `off` from before this release | the theme without falling pictures |
| `none` | the normal look |

# Research: Occasion Themes

## 1. Where the settings live

- **Decision**: one row in `judge_miscconfig`, `site_theme`, holding JSON: the mode (`schedule` or
  `manual`), the look picked by hand and the schedule.
- **Rationale**: no schema change, and one save changes everything together. A plain `noel` or `tet`
  from before reads as picked by hand, so a site set to Tết stays so on release.
- **Cost**: a version from before the schedule cannot read the JSON, so after a rollback it shows the
  normal look until the row is set again.
- **Alternatives considered**: a new table (too much for a few rows a year); a second row
  `site_theme_schedule` (this feature's first version; replaced when it was merged with the
  theme schedule).

## 2. Who decides which theme shows

- **Decision**: the API, on each request, from the date in Vietnam.
- **Rationale**: one rule for all web workers and replicas, no job to miss at midnight. The web app
  already asks at most once a minute per worker and puts the answer into the first HTML, so there is
  no flash.
- **Alternatives considered**: a scheduled job that rewrites the row (needs a lock, can be missed);
  deciding in the browser (flash, wrong clocks).

## 3. Yearly days

- **Decision**: a schedule row has two full dates, both included, and may repeat every year. A
  range may run over New Year; a yearly one must be shorter than a year.
- **Rationale**: one kind of row covers a single event and a yearly occasion, and one theme can have
  several rows. The API suggests the usual days of each theme, so an admin need not type them.
- **Alternatives considered**: month × 100 + day, one range per theme (this feature's first version:
  no single events, no second range).

## 4. The date of Tết

- **Decision**: a table for 2027–2040, by the Vietnamese calendar. A yearly Tết row must hold the first
  day of a lunar year and keeps its number of days before and after it, at most 30 each.
- **Rationale**: computed with Hồ Ngọc Đức's algorithm at UTC+7. The Chinese calendar gives another
  day in 2030 (3 February instead of 2), so a common library would be wrong. A table is easy to check.
- **Alternatives considered**: the algorithm in the API (a hundred lines for one day a year).

## 5. Two themes on one day

- **Decision**: refused on saving, naming the two rows. Yearly rows are compared run by run, through
  2040 when one of them is Tết.
- **Rationale**: Tết moves, so some overlaps happen only in some years (a late Tết in 2034 reaches
  6 March).
- **Alternatives considered**: a priority order (an admin would wonder why a theme does not show).
- **Exception**: Tết with Valentine's Day. With the suggested days they meet in 6 of the 14 years, so
  refusing would make it impossible to schedule both. Tết shows, and the page says so.

## 6. Colours

- **Decision**: each theme sets a hue, two main colours and navbar colours; shared rules derive the
  rest. All navbar values are variables set by every theme.
- **Rationale**: about 15 lines per theme instead of 65. A preview inside a page with another theme
  takes its values from the nearest element, so it keeps its own colours.
- **Alternatives considered**: pictures of each theme as previews (go stale).

## 7. The 30/4 look

- **Decision**: red navbar, blue below it, a little yellow; the flag of the National Liberation
  Front, small, on the logo; doves falling.
- **Rationale**: chosen by the project owner after seeing a half red, half blue navbar with and
  without stars. The flag is that of a real organization, so its layout is fixed in the spec.

## 8. A visitor's own choice

- **Decision**: kept in the browser. The page is sent with the theme, and a one-line script in `<head>`
  takes it off before the first paint for those who chose the normal look.
- **Rationale**: nginx gives one cached page to all guests, so the server cannot know the choice; this
  way there is no flash and no extra request.
- **Alternatives considered**: a cookie read by the server (one guest's choice would be cached for
  others, or every page needs three cached copies); a column on the profile (a schema change, and
  nothing for guests).

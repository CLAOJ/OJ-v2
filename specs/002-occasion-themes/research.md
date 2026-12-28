# Research: Occasion Themes

## 1. Where the settings live

- **Decision**: two rows in `judge_miscconfig`: `site_theme` (the theme on by hand) and
  `site_theme_schedule` (JSON with the days of each theme).
- **Rationale**: no schema change; `site_theme` keeps its meaning, so a site set to Tết stays so on
  release; an older version still reads it after a rollback.
- **Alternatives considered**: a new table (migration for ten small records); one JSON row (would
  change what `site_theme` means); a value `auto` in `site_theme` (was built, then dropped: it could
  not hold days).

## 2. Who decides which theme shows

- **Decision**: the API, on each request, from the date in Vietnam.
- **Rationale**: one rule for all web workers and replicas, no job to miss at midnight. The web app
  already asks at most once a minute per worker and puts the answer into the first HTML, so there is
  no flash.
- **Alternatives considered**: a scheduled job that rewrites the row (needs a lock, can be missed);
  deciding in the browser (flash, wrong clocks).

## 3. Yearly days

- **Decision**: whole numbers, month × 100 + day; both ends count; a first day after the last day
  runs over New Year.
- **Rationale**: compares without dates or time zones, and has no year to go stale.
- **Alternatives considered**: full dates (admins would enter them each year).

## 4. The date of Tết

- **Decision**: a table for 2027–2040, by the Vietnamese calendar; days are counted from it.
- **Rationale**: computed with Hồ Ngọc Đức's algorithm at UTC+7. The Chinese calendar gives another
  day in 2030 (3 February instead of 2), so a common library would be wrong. A table is easy to check.
- **Alternatives considered**: the algorithm in the API (a hundred lines for one day a year).

## 5. Two themes on one day

- **Decision**: refused on saving, checked for every day of 2027–2040.
- **Rationale**: Tết moves, so some overlaps happen only in some years (a late Tết in 2034 reaches
  6 March). About 5,000 days × 11 themes take milliseconds.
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

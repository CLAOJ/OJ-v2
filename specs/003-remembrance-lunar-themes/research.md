# Research: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

Only what differs from [002's research](../002-occasion-themes/research.md).

## 1. Lunar days

- **Decision**: turn `tetDays` into a table of days per lunar theme: `tet`, `hung-kings` (Giỗ Tổ) and
  `mid-autumn` (Trung Thu), each for 2027–2040. The functions that follow Tết take their days from it.
- **Rationale**: the rule is the same for all three; only the days differ. They were computed with Hồ
  Ngọc Đức's algorithm at UTC+7, which gives all 14 Tết dates already in the code, and for 2023–2026
  the known days of both festivals (such as 18/4/2024 and 17/9/2024).
- **Alternatives considered**: the algorithm in the API (a hundred lines for three days a year); a
  lunar library (most follow the Chinese calendar).

## 2. Themes that may share a day

- **Decision**: a table `themeGivesWay`: `valentine` gives way to `tet`, `reunification` to
  `hung-kings`. Both the overlap check and the choice of the day's theme read it.
- **Rationale**: replaces a special case that would otherwise be written twice in two places. With the
  suggested days, the only new meeting through 2040 is 28/4/2034.
- **Alternatives considered**: a priority number per theme (would silently allow every overlap).

## 3. Which themes English users see

- **Decision**: a list `english` of theme names in the `site_theme` settings. When it is missing, as in
  every saved setting today, it reads as the five of FR-017; an empty list means none.
- **Rationale**: saved with the schedule in one go, no migration. A list belongs to the theme and not to
  a row, because a theme can have several rows or be chosen by hand.
- **On saving**: a request without `english` keeps the stored list, so an admin tab opened before the
  release cannot wipe it.
- **Alternatives considered**: a flag on each schedule row (does not cover a theme chosen by hand).

## 4. Two answers from the public route

- **Decision**: `GET /api/site-theme` adds `english_theme` beside `theme`.
- **Rationale**: the web worker keeps one copy a minute and needs both. The answer still says nothing
  about the caller. With two themes on one day, `english_theme` is chosen among the visible ones
  (FR-021), which the web app could not work out from `theme` alone.
- **Alternatives considered**: a query parameter (two requests); sending the switches to the browser
  (a second copy of the rule).

## 5. Where the account option lives

- **Decision**: a new v2-owned table `user_preference`, one row per profile, with
  `vietnamese_occasions`. No row means off.
- **Rationale**: `judge_profile` is a Django-era table, and changing it needs SQL by hand on production.
  AutoMigrate creates a v2 table at boot.
- **Alternatives considered**: a column in `notification_preference` (not about notifications); reusing
  `judge_profile.site_theme` (means light or dark, shared with v1); browser storage (the spec asks for
  all devices).

## 6. The right look in the first HTML

Page HTML is cached for 15 seconds and shared between signed-in visitors on the public pages, so the
server may not simply look up the user.

- **Decision**: a cookie `vn_occasions=1`, set and cleared by the API. The web layout reads it, and nginx
  adds it to the page cache key, as it does for `$v2_logged_in`.
  - Set by `GET /user/me`, which every signed-in page load calls, and by `PATCH /user/me`. The header is
    only sent when the browser's cookie is out of date.
  - Honoured only with a session cookie. nginx turns it into 0 or 1, so an invented value cannot fill
    the cache.
  - `httpOnly` and `SameSite=Lax`: only the web server reads it.
- **When it changes under an open page** (login, logout, saving the option, the option changed on
  another device): a small component compares the signed-in user's option with the one the page was
  rendered with, and asks Next.js to render the layout again. This is one place for all sign-in ways,
  because each ends in `/user/me`. The dependencies do not change if the browser refuses the cookie, so
  it cannot loop.
- **Known limit**: on a second device that was already signed in, the first page after the change still
  arrives with the old look and corrects itself a moment later. Every later page is right at once.
- **Alternatives considered**: both looks in the HTML and a script that picks one (the logo, falling
  pictures and button would all have to be built twice); taking signed-in English users out of the page
  cache (slower for them, and needs the same nginx change); fixing the look after load (flash on every
  page).

## 7. A theme with nothing falling

- **Decision**: `falling: []` for `martyrs-day`. The hook treats it like reduced motion: two steps, theme
  and normal look. Nothing is saved until the visitor clicks.
- **Rationale**: the two-step path exists and is tested.

## 8. Looks

Starting values. The contrast test in `SeasonalEffects.test.tsx` covers every theme in `SEASONS` and
decides; `navColor` must equal `--nav`.

| Theme | Key | `--nav` | Trim | Logo | Falling |
|---|---|---|---|---|---|
| Giỗ Tổ | `hung-kings` | `128 45% 19%`, a leafy green | gold with thin leaf-green gaps | `lac-bird` | `lac-bird`, `leaf`, upright |
| 27/7 | `martyrs-day` | `165 32% 9%`, almost black | plain candle gold | `candle-lotus` | none |
| Trung Thu | `mid-autumn` | `228 52% 22%` | red and yellow like lantern paper | `star-lantern` | `star-lantern`, `mooncake`, upright |

- **Four greens**: Noel (`155 60% 14%`) keeps its red and white stripes and Santa hat; 20/11
  (`168 38% 17%`) its wooden line and graduation cap. Giỗ Tổ is lighter and yellower, 27/7 nearly black.
  All four are compared side by side (SC-005).
- **Pictures**: drawn as SVG like the others, readable at 10–22 px on light and dark. The Lạc bird
  follows the flying bird of the Đông Sơn drum: long bill, crest, long tail, seen from the side. The
  star lantern has a ring, see-through paper sections and tassels.
- **Order**: `SEASONS` moves to calendar order (Noel last), so the lists and previews follow the year.

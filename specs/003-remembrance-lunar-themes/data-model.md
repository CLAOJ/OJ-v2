# Data Model: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

## Themes (in code)

New names in `seasonalThemes`, in calendar order: `tet`, `valentine`, `women-day`, **`hung-kings`**,
`reunification`, `birthday`, **`martyrs-day`**, `independence`, **`mid-autumn`**, `vn-women-day`,
`halloween`, `teacher-day`, `culture-day`, `noel`.

| Theme | Suggested, first run | Yearly days follow |
|---|---|---|
| `hung-kings` | 2027-04-14 – 2027-04-16 | the 10th of the third lunar month |
| `martyrs-day` | 2027-07-25 – 2027-07-27 | the solar date |
| `mid-autumn` | 2027-09-10 – 2027-09-15 | the 15th of the eighth lunar month |

**Lunar days**: one list of 14 days (2027–2040) per lunar theme; the values are the table in FR-009.

**Gives way**: `valentine` → `tet`, `reunification` → `hung-kings`.

## Settings: `site_theme` in `judge_miscconfig` (JSON)

| Field | Rule |
|---|---|
| `mode`, `theme`, `schedule` | as before |
| `english` (new) | names of the themes shown to English users. Each must be a known theme, else `invalid`. Stored without repeats, in calendar order. Missing: `valentine`, `women-day`, `birthday`, `halloween`, `noel`. Empty: none. |

A yearly row of a lunar theme must hold that theme's festival day in a known year and reach at most 30
days from it on either side, else it is refused: code `tet` for Tết as before, `lunar` for the others.

## Which theme shows on a day

| | By hand | By schedule |
|---|---|---|
| Everyone (`theme`) | the chosen one | the row that holds the day; of two, the one that does not give way |
| English without the option (`english_theme`) | the chosen one if in `english`, else `default` | the same, among rows whose theme is in `english`; else `default` |

The web app uses `theme` when the page is in Vietnamese, or when the visitor has a session and the
cookie `vn_occasions=1`. Otherwise it uses `english_theme`.

## Table `user_preference` (new, v2-owned) — `models.UserPreference`

Choices of a user that have no place in `judge_profile`. No row means every default.

| Column | Type | Null | Notes |
|---|---|---|---|
| `profile_id` | BIGINT UNSIGNED | N | PK, not auto-increment; `judge_profile.id`, not `auth_user.id` |
| `vietnamese_occasions` | TINYINT(1) | N | default 0; "Show Vietnamese occasions" |

- Saved with an upsert, so two first saves at once leave one row.
- Read and written only by its owner, through `/user/me`. Included in the user's data export.
- A closed account keeps the row: it holds one yes or no and nothing personal, and the profile stays.

## Cookie `vn_occasions`

`1` when the option is on, absent when off. `Path=/`, `httpOnly`, `SameSite=Lax`, one year, `Secure`
under the same rule as the session cookies. Set by the API only. Ignored without a session.

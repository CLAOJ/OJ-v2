# Data Model: Lunar Calendar Switch for Theme Schedules

No table changes. The schedule stays JSON in the `site_theme` row of `judge_miscconfig`.

## Schedule row

| Field | Rule |
|---|---|
| `theme` | a known theme |
| `lunar` (new) | `start` and `end` are in the Vietnamese lunar calendar. Missing: an old row, see below |
| `yearly` | repeats every year of its calendar |
| `start`, `end` | `YYYY-MM-DD`, or `MM-DD` in a yearly row; both the same form |

- Years 2000–2099. A lunar day is 1–30 of month 1–12; day 30 is the last day of a 29-day month.
- `MM-DD` with an end before the start ends in the next year.
- With a year, a yearly row starts with that run. Without one, it runs every year.
- A yearly or lunar row is shorter than one year of its calendar.
- **Order matters**: of the rows that hold a day, the first that the visitor may see shows.

| Refused with | When |
|---|---|
| `theme` | unknown theme |
| `date` | a day that does not exist, a year out of range, or a year missing where it is needed |
| `order` | the end is before the start |
| `too_long` | a yearly or lunar row of a year or longer |

`tet`, `lunar` and `overlap` are no longer sent.

## Old rows

| Old row | Read as |
|---|---|
| yearly `tet`, `hung-kings`, `mid-autumn` | lunar, with the lunar days of the stored run |
| any other | solar, unchanged |

If any row is old, `tet` moves above `valentine` and `hung-kings` above `reunification`.

## Suggested days

`tet` 16/12 – 7/1, `hung-kings` 8/3 – 10/3 and `mid-autumn` 10/8 – 15/8 are lunar; the other eleven keep
their solar days. All are yearly without a year.

## Lunar calendar (in code, package `lunar`)

Per lunar year 2000–2099: solar date of its first day, leap month or 0, length of each month. Invariant: a
year's days add up to the first day of the next.

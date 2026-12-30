# Research: Lunar Calendar Switch for Theme Schedules

## 1. Source of the lunar calendar

- **Decision**: a table in the code, one line per lunar year 2000–2099: first day, leap month, and which
  months have 30 days. It was worked out with the published Vietnamese rules (new moon and winter solstice
  at UTC+7, first month without a principal term is the leap month) and compared with two references.
- **What was compared** (2026-12-29, every month from 2000 to 2099):

  | Compared with | Months | Different |
  |---|---|---|
  | Hong Kong Observatory conversion tables, same method at UTC+8 | 1237 | 1 (August 2097) |
  | Hồ Ngọc Đức's published Vietnamese table, UTC+7 | 1237 | 3: 2054 month 4, 2072 month 11, 2077 month 10 |

  In all four the new moon is within about two minutes of midnight. A more precise formula (Meeus,
  *Astronomical Algorithms*, chapter 49) puts the three Vietnamese ones within 75 seconds of midnight, and
  the unknown future rotation of the Earth moves them by about as much. The table takes the published
  Vietnamese day for these three. No suggested day of the three festivals is in them.
- **Rationale**: a table cannot drift, needs no floating point in the server, and one line can be
  corrected if the state calendar ever says otherwise. It works without any outside service (FR-012).
- **Alternatives considered**:
  - *The usual short formula in Go*: wrong in the three months above.
  - *Copying Hồ Ngọc Đức's table or script*: its licence allows non-commercial use only. It was used to
    check, not copied.
  - *A Go lunar library*: most follow the Chinese calendar, which has another Tết in 2030 and 2053.
  - *An online service*: breaks FR-012.
- **Still open**: comparing the next years with the calendar printed by the state (SC-001).

## 2. Where dates are worked out

- **Decision**: only in the API. A new `POST /api/admin/site-theme/preview` takes unsaved rows and answers
  their solar days, the same days in the other calendar, and the clashes of the next 12 months.
- **Rationale**: principle IV. The rule for leap months exists once, beside the code that shows the theme.
- **Alternatives considered**: the same rules in TypeScript (two copies that can disagree); sending the
  month table to the page (still a second copy of the run rules); `GET` with the rows in the address (long
  schedules outgrow it).
- The admin group writes every request to the audit log, reads too. The page waits 300 ms after the last
  change before it asks, so that one edit gives one entry.

## 3. How days are stored

- **Decision**: rows get `lunar`. `start` and `end` are in the row's own calendar. A yearly row may leave
  out the year (`"03-08"`), which means every year. With a year, that is its first run, as before.
- **Rationale**: the page hides the year of yearly rows, so it must not have to invent one. Rows saved
  earlier keep their first run (FR-018).
- **Alternatives considered**: always storing a year (the page would have to guess, and 29/02 needs a leap
  year); separate day and month fields (another shape for the same thing).

## 4. Rows saved before the switch

- **Decision**: a stored or submitted row without `lunar` is an old one. A yearly `tet`, `hung-kings` or
  `mid-autumn` row is read as a lunar row with the lunar days of its stored run. If a schedule has old rows,
  Tết is moved above Valentine's Day and Giỗ Tổ above 30/4. Nothing is written until an admin saves.
- **Rationale**: no SQL, and a page opened before the release can still save. Old schedules cannot hold any
  other shared day, because those were refused.

## 5. Shared days

- **Decision**: the first row that holds the day and that the visitor may see shows. The overlap check, its
  error codes and `themeGivesWay` go.
- **Effect**: reading the theme no longer compares all rows, which `docs/follow-ups.md` lists as slow.

## 6. Leap months

- **Decision**: the end of a run is always in the regular month. The start is too when both are in the same
  month; otherwise it is in the leap month when its month has one, the last such day before the end.
- **Rationale**: keeps a run its usual length (FR-009).

# Feature Specification: Lunar Calendar Switch for Theme Schedules

**Feature Branch**: none created by this spec

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "Add lunar calendar support for lunar occasions for site theme (Vietnam lunar calendar, must find a reliable source that handle special year with extra month). Add a toggle button "use lunar calendar" per occasion."

This builds on `specs/003-remembrance-lunar-themes/spec.md`. Today, yearly rows for Tết, Giỗ Tổ and Trung Thu follow the lunar calendar without saying so in the row, the admin still types solar dates, and the dates end in 2040. This spec replaces FR-008, FR-009 and FR-013 of spec 003 where they concern lunar days, and FR-010 on shared days. Everything else there still holds.

"Occasion" means one row of the theme schedule: a theme and the days it is on.

## Clarifications

### Session 2026-12-29

- Q: What happens when two occasions fall on the same day? → A: Both may be saved. The one higher in the schedule list (smaller number) shows.
- Q: Which list decides the winner on a shared day, the numbered schedule rows or the fixed theme order? → A: The row number, and each row gets up/down buttons. The page also warns about clashes in the coming days.
- Q: Is it fine that Tết starts on 16/12 lunar, in some years a day earlier than now? → A: Yes.
- Q: May a lunar row leave out the festival day itself? → A: Yes.
- Q: How are the days of a yearly occasion shown? → A: As dd/mm only, without the year.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Schedule an occasion by its lunar date (Priority: P1)

An admin adds Giỗ Tổ, turns on "Use lunar calendar" in its row, and enters 8/3 to 10/3 as people in Vietnam know it. The page shows which solar days that means, and the theme shows on the right days every year.

**Why this priority**: This is the request. The admin no longer has to look up solar dates or know which themes are treated specially.

**Independent Test**: Save a yearly lunar row for 8/3 – 10/3 and compare the days it runs on with the reference table (FR-007).

**Acceptance Scenarios**:

1. **Given** a row with "Use lunar calendar" on, **When** the admin enters 8/3 to 10/3, **Then** the row shows the solar days of its next run before saving (14/04 – 16/04 for a yearly row in 2027).
2. **Given** that row is saved every year, **When** it is 14, 15 or 16 April 2027 in Vietnam, **Then** visitors see the theme, and on 13 and 17 April they do not.
3. **Given** the same row, **When** the next year comes, **Then** it runs on 2/4 – 4/4/2028 with no action.
4. **Given** a lunar row that is not yearly, **When** its run in the chosen lunar year is over, **Then** it is marked as past and does not run again.
5. **Given** a lunar row from 16/12 to 7/1, **When** it is saved, **Then** it runs across the lunar new year as one run.

---

### User Story 2 - Years with an extra month stay right (Priority: P1)

About every three years the lunar year has a thirteenth, "leap" month that repeats the number of the month before it. The occasion shows once, around the regular month, as it is celebrated in Vietnam.

**Why this priority**: A theme shown a month late, or twice, is worse than none. The request names this case.

**Independent Test**: Check runs in 2028 (leap fifth month), 2031 (leap third month) and 2033 (leap eleventh month) against the reference table.

**Acceptance Scenarios**:

1. **Given** Giỗ Tổ on 8/3 – 10/3 every year, **When** it is 2031, which has a leap third month, **Then** the theme shows from 30/3 to 1/4/2031 and not again in the leap month.
2. **Given** a yearly row on 5/5 lunar, **When** it is 2028, which has a leap fifth month, **Then** it runs on 28/5/2028 only.
3. **Given** a leap eleventh month in 2033, **When** Tết 2034 comes, **Then** the Tết theme includes 19/2/2034, the first day of that year.
4. **Given** a row from 25/6 to 5/7 lunar in a year with a leap sixth month, **Then** it starts on 25 of the leap month, so the run is not a month longer than usual.

---

### User Story 3 - Switch a row between the calendars (Priority: P2)

Every row has the switch. It starts on for Tết, Giỗ Tổ and Trung Thu and off for the others, and the admin can change it.

**Why this priority**: It makes visible what is hidden today, and lets an admin decide. The three lunar occasions already work without it.

**Independent Test**: Turn the switch on and off in rows of a lunar and a solar theme, and check the entered days and the saved result.

**Acceptance Scenarios**:

1. **Given** the admin adds Tết, Giỗ Tổ or Trung Thu, **Then** the switch is on. For every other theme it is off.
2. **Given** a row with days filled in, **When** the admin turns the switch on or off, **Then** the days change to the same days in the other calendar.
3. **Given** a yearly row for Tết, Giỗ Tổ or Trung Thu, **When** the switch is turned off, **Then** the page warns that the festival moves in the solar calendar, and still allows saving.
4. **Given** a row with the switch off, **Then** it takes solar dates and repeats on the same solar dates, whatever its theme.

---

### User Story 4 - Occasions may share days (Priority: P2)

An admin schedules occasions without working out in which years a lunar one meets a solar one. On a shared day, the occasion higher in the list shows.

**Why this priority**: Lunar occasions move, so clashes far in the future would otherwise block saving.

**Independent Test**: Save two rows that share a day, and check the theme on that day, before it and after it.

**Acceptance Scenarios**:

1. **Given** Giỗ Tổ is above 30/4 in the list, both yearly with their suggested days, **When** it is 28/4/2034, **Then** visitors see Giỗ Tổ, and on 29/4 they see the 30/4 theme.
2. **Given** any two rows that share days, **When** the admin saves, **Then** the schedule is accepted.
3. **Given** the higher row is hidden from English users and the lower is not, **When** an English user opens the site on a shared day, **Then** they see the lower one.
4. **Given** 30/4 is above Giỗ Tổ, **When** the admin moves Giỗ Tổ up past it and saves, **Then** Giỗ Tổ shows on the days they share.
5. **Given** Tết and Valentine's Day share days within the next 12 months, **When** the admin opens the page, or edits or moves a row so that this becomes true, **Then** a warning names both rows, the shared days and the theme that will show, and saving still works.
6. **Given** two rows first share a day more than 12 months from now, **Then** there is no warning yet.

---

### User Story 5 - Existing schedules carry on (Priority: P2)

After the release, saved schedules still work, and the admin sees the lunar rows with the switch already on.

**Why this priority**: The site is live, and Tết 2027 is weeks away.

**Independent Test**: Save a schedule in the version before the release, release, then compare the runs.

**Acceptance Scenarios**:

1. **Given** saved yearly rows for Tết, Giỗ Tổ and Trung Thu, **When** the release goes out, **Then** their current or next run keeps its solar days, and the rows show the switch on with the matching lunar days.
2. **Given** saved rows that are not yearly, or are for other themes, **Then** the switch is off and nothing about them changes.

### Edge Cases

- **Day 30 in a month of 29 days**: the last day of that month counts instead. A row for 30/12 therefore always falls on Tết Eve.
- **Vietnamese and Chinese calendars differ**: the Vietnamese date counts. Tết 2030 is on 2/2, a day before the Chinese new year.
- **Solar day inside a leap month**: when the switch is turned on for such a day, the row takes the same day of the regular month, and the solar days shown let the admin see the change.
- **Three or more rows share a day**: the highest one the visitor may see shows.
- **Yearly row across the new year**, such as 20/12 to 05/01: an end earlier in the year than the start means the next year.
- **"Every year" turned off**: the year appears again, filled in from the current or next run.
- **29/02 in a yearly solar row**: as today, it is left out in years without that day.
- **After the last known year**: the row has no next run and is marked as past. The page says until which year lunar dates are known.
- **Day that does not exist**, such as 31/3 lunar or month 13: refused, and the message names the row.
- **Solar days cannot be worked out while the admin types** (incomplete day, failed request): the row says so and keeps what was typed.

## Requirements *(mandatory)*

### Functional Requirements

**The switch**

- **FR-001**: Every row of the theme schedule MUST have a "Use lunar calendar" switch, saved with the row.
- **FR-002**: The switch MUST start on when Tết, Giỗ Tổ or Trung Thu is added or chosen in a new row, and off for every other theme.
- **FR-003**: With the switch on, the start and end MUST be entered as a lunar day and month. A row that is not yearly also takes the lunar year.
- **FR-004**: A lunar row MUST show the solar start and end of its current or next run, and update them before saving when its days change.
- **FR-005**: Turning the switch on or off MUST convert the entered days to the other calendar instead of clearing them.
- **FR-006**: The page MUST warn, without blocking, when a yearly row for Tết, Giỗ Tổ or Trung Thu has the switch off.
- **FR-022**: A yearly row, solar or lunar, MUST be entered and shown as day and month only (dd/mm), without a year, and so MUST its next run. A row that is not yearly MUST show the year. A new yearly row runs every year, starting with its current or next run.

**The calendar**

- **FR-007**: Lunar dates MUST follow the Vietnamese calendar, reckoned in Vietnam time (UTC+7), not the Chinese one. For the three festivals they MUST match the table in FR-009 of spec 003 for 2027–2040, and through 2099 they MUST match a published Vietnamese calendar.
- **FR-008**: Leap months MUST be placed by the Vietnamese rules. From 2027 to 2099 the leap months are:

  | Year | 2028 | 2031 | 2033 | 2036 | 2039 | 2042 | 2044 | 2047 | 2050 |
  |---|---|---|---|---|---|---|---|---|---|
  | Leap month | 5 | 3 | 11 | 6 | 5 | 2 | 7 | 5 | 3 |

  | Year | 2052 | 2055 | 2058 | 2061 | 2063 | 2066 | 2069 | 2071 | 2074 |
  |---|---|---|---|---|---|---|---|---|---|
  | Leap month | 8 | 6 | 4 | 3 | 7 | 5 | 4 | 8 | 6 |

  | Year | 2077 | 2080 | 2082 | 2085 | 2088 | 2090 | 2093 | 2096 | 2099 |
  |---|---|---|---|---|---|---|---|---|---|
  | Leap month | 4 | 3 | 7 | 5 | 4 | 8 | 6 | 4 | 2 |

- **FR-009**: A lunar day and month MUST mean the regular month, never the leap one, with one exception: a run that starts in one month and ends in a later one MUST start on the last such day before its end, even if that is in a leap month.
- **FR-010**: Day 30 MUST mean the last day of the month in months of 29 days.
- **FR-011**: Lunar dates MUST be known through lunar year 2099. The page MUST name that year next to the schedule.
- **FR-012**: Showing the right theme MUST NOT depend on any outside service being reachable.

**Saving**

- **FR-013**: A lunar row MUST be refused when a day does not exist, its year is outside the known range, or its run lasts a lunar year or longer. Nothing is saved, and the message names the row.
- **FR-014**: Rows MUST be allowed to share days, whatever their themes. On a shared day the row higher in the schedule list (smaller number) MUST show, among those the visitor may see. The page MUST explain this next to the schedule. No pair of themes has a rule of its own any more.
- **FR-023**: Each row MUST have buttons to move it up and down. The row numbers follow at once, and the new order takes effect when saved. A new row goes to the bottom.
- **FR-024**: The page MUST warn, without blocking, about every pair of rows that shares a day from today through the next 12 months. The warning MUST name both rows, the days they share and the theme that will show, and follow unsaved changes to days and order.
- **FR-015**: A lunar row MUST NOT have to include the festival day or stay within 30 days of it, since the admin now enters the lunar days directly.
- **FR-016**: The suggested days of the three lunar themes MUST be lunar days: Tết 16/12 – 7/1, Giỗ Tổ 8/3 – 10/3, Trung Thu 10/8 – 15/8.

**Release**

- **FR-017**: Saved yearly rows for Tết, Giỗ Tổ and Trung Thu MUST read as lunar rows whose current or next run keeps its solar days. All other saved rows MUST stay solar and unchanged.
- **FR-018**: What visitors see on the day of the release MUST NOT change. A saved yearly row whose first run is still to come MUST NOT start earlier than that run. Saved rows MUST be ordered so that Tết still shows over Valentine's Day, and Giỗ Tổ over 30/4.
- **FR-019**: All new texts MUST be available in natural Vietnamese and English. The switch is called "Dùng âm lịch" in Vietnamese.
- **FR-020**: The schedule MUST be usable on a phone, including the switch, the lunar day fields and the buttons that move a row.
- **FR-021**: Reading and changing the schedule MUST need the same permissions as today.

### Key Entities

- **Schedule row (occasion)**: a theme, its start and end, whether it repeats every year, and now which calendar its days are in. Its place in the list decides which theme shows on a shared day.
- **Lunar day**: a day and month of the Vietnamese lunar calendar, with a lunar year where one is needed.
- **Vietnamese lunar calendar**: for each lunar year, the solar day each month starts on, its length, and which month, if any, is a leap month.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For every year from 2027 to 2099, the days of Tết (1/1), Giỗ Tổ (10/3) and Trung Thu (15/8) match a published Vietnamese calendar, with no wrong day.
- **SC-002**: In all 27 leap years of that period, each yearly lunar row runs exactly once.
- **SC-003**: An admin who knows only the lunar date can schedule an occasion in under one minute without looking up a solar date.
- **SC-004**: An admin can add all fourteen themes with their suggested days and save them in one go.
- **SC-005**: No visitor sees a different theme on the day of the release, and Tết 2027 runs on the days scheduled before it.
- **SC-006**: Once scheduled, the lunar occasions need no action until 2099.
- **SC-007**: Every clash in the next 12 months is on the page before it happens, with the theme that will show.

## Assumptions

Source of the calendar:

- The reference is the published rules and method of Hồ Ngọc Đức, [Computing the Vietnamese lunar calendar](https://www.xemamlich.uhm.vn/calrules_en.html): months start on the day of the new moon at 105° East, the winter solstice is always in month 11, and in a year with 13 months the first month without a principal term is the leap month.
- On 2026-12-29 every month from 2000 to 2099 was compared with Hồ Ngọc Đức's published Vietnamese table. The method differed in three months (in 2054, 2072 and 2077) whose new moon is within about a minute of midnight; the site takes the published day there. The same method for China's time zone matched the Hong Kong Observatory's tables in all but one of 1,237 months. The 42 festival dates the site already uses for 2027–2040 are the same.
- It has not been compared with the calendar the Vietnamese state prints. That check is still to be done for the coming years.
- The state calendar decides if the two ever differ.

Chosen as defaults:

- "Coming" clashes are those in the next 12 months. Later ones are not shown, because lunar occasions meet others in many far-off years.
- "Per occasion" means per schedule row, and every theme has the switch, not only the three lunar ones.
- The known range ends in 2099, the last year the schedule accepts today. Shared days no longer limit it. Dates this far ahead may shift by a day if the state calendar is revised.
- The suggested Tết start is 16/12. This is the day already suggested for 2027. In years when month 12 has 30 days, it is one day earlier than the present rule of 14 days before Tết. The same holds for saved Tết rows after their next run.

Out of scope:

- Showing lunar dates anywhere else on the site, such as contests or profiles.
- Lunar calendars of other countries.
- A choice to celebrate in the leap month.
- New themes, or changes to how themes look or which ones English users see.

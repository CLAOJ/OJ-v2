# Feature Specification: Occasion Themes

> **Extended (2026-12-29).** [003-remembrance-lunar-themes](../003-remembrance-lunar-themes/spec.md)
> adds three themes, and people who use the site in English no longer see every theme.

> **Merged with the theme schedule (2026-12-28).** The looks, pictures and visitor choice are as
> described here. The admin page, its API and the stored settings are those of
> `docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md`.

**Feature Branch**: `acsfid/occasion-themes`

**Created**: 2026-12-28

**Status**: Draft

**Input**: User description: "all we have determined": themes for nine more occasions beside Noel and Tết, a 30/4 theme with a red navbar and blue and yellow below it, and an admin page where themes are turned on and off by hand or show by themselves on a range of days.

## Clarifications

### Session 2026-12-28

- Q: What does the navbar button for the theme do for a visitor? → A: Each click goes to the next step: full theme, theme without falling pictures, no theme, and round again.
- Q: When Valentine's Day falls inside the Tết period and both themes are set to show by themselves, which one should visitors see? → A: Tết wins on shared days, Valentine's shows on whatever days are left; all other pairs of themes are still refused.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The site dresses up for an occasion (Priority: P1)

A visitor who opens the site during an occasion sees its colours, a decoration on the logo and small pictures falling down the page. Reading and solving problems works as on any other day.

**Why this priority**: This is what visitors get. Without the looks there is nothing to manage.

**Independent Test**: Turn on each theme in turn and open the home page and a problem page, on a computer and a phone, in light and dark mode.

**Acceptance Scenarios**:

1. **Given** any of the eleven themes is showing, **When** a visitor opens the home page, **Then** navbar, page colours, logo decoration and falling pictures are those of that occasion, from the first moment the page appears.
2. **Given** a theme is showing, **When** a visitor opens a problem, contest, submission or admin page, **Then** the colours stay and nothing falls over the content.
3. **Given** a theme is showing, **When** a visitor, signed in or not, clicks the theme button in the navbar again and again, **Then** the site goes from the full theme to the theme without falling pictures, to its normal look, and back to the full theme.
4. **Given** a visitor whose device asks for reduced motion, **When** a theme is showing, **Then** nothing falls, and the button goes between the theme and the normal look.
5. **Given** the 30/4 theme, **When** a visitor opens any page, **Then** the whole navbar is red, blue is the main colour below it with a little yellow, the logo carries the small flag of the National Liberation Front (red over blue, one upright yellow star), and only white doves fall.
6. **Given** a visitor chose the normal look, **When** they open or reload any page in that browser, **Then** the theme does not appear, not even for a moment, and other visitors still see it.

---

### User Story 2 - An admin turns a theme on or off (Priority: P1)

An admin opens one page, sees what every theme looks like and which one is showing, and turns one on or off with a switch.

**Why this priority**: Before this, an admin had to type an exact word into a general settings list, and a typing error gave no message.

**Independent Test**: Turn a theme on, open the site as a guest, turn it off, and open it again.

**Acceptance Scenarios**:

1. **Given** no theme is on, **When** the admin turns on "Show now" for one, **Then** visitors see it within about a minute, whatever the date.
2. **Given** a theme is on by hand, **When** the admin turns on another, **Then** only the new one is on.
3. **Given** a theme is on by hand, **When** the admin turns it off, **Then** the site shows the theme whose days include today, or its normal look.
4. **Given** the page is open, **Then** it says which theme is showing and whether that is by hand or because of the date, and shows a preview of each theme in its own colours, also while another theme is showing.
5. **Given** a user without the permission for site settings, **When** they try to read or change the themes, **Then** they are refused.

---

### User Story 3 - Themes that show by themselves (Priority: P2)

An admin gives a theme a range of days once, and it shows on those days every year.

**Why this priority**: Most occasions last a few days. Nobody should have to remember to switch at midnight.

**Independent Test**: Give a theme a range that includes today and turn on "Show by itself"; then move the range away from today.

**Acceptance Scenarios**:

1. **Given** a theme with days from 6/3 to 8/3 shows by itself, **When** it is 6, 7 or 8 March in Vietnam, **Then** visitors see it, and on 5 and 9 March they do not.
2. **Given** Tết shows by itself from 14 days before to 6 days after, **When** the year changes, **Then** its days follow the Vietnamese lunar calendar with no action, and the page shows the dates for the next Tết.
3. **Given** two themes that show by themselves, other than Tết with Valentine's Day, **When** the admin gives them a day in common, in any year, **Then** nothing is saved and the page names both themes and the day.
4. **Given** a theme is on by hand, **When** the days of another theme come, **Then** the one turned on by hand stays.
5. **Given** the admin picks days while the theme does not show by itself, **When** they save, **Then** the days are kept for later.
6. **Given** Tết and Valentine's Day both show by themselves, **When** they have a day in common, as on 14/2/2029, **Then** the days are saved and visitors see Tết on that day; in a year when 14/2 is outside the days of Tết, they see Valentine's Day.

### Edge Cases

- **Falling pictures turned off before this release**: they stay off and the colours stay.
- **Normal look chosen, next occasion comes**: the visitor still sees the normal look until they click the button.
- **Browser that refuses to store the choice**: it lasts until the page is left.
- **Range over New Year**: from 15/12 to 2/1 includes both ends and every day between.
- **Shorter month**: changing the month of 31/12 to February gives 29/2, never a day that does not exist.
- **Tết in January**: the days before it may start in the previous year.
- **Valentine's Day inside Tết**: Tết shows. An admin who wants Valentine's Day that year turns it on by hand.
- **Tết date unknown**: after the last year the calendar is known for (2040), the page says so and Tết must be turned on by hand.
- **Settings damaged or missing**: the theme on by hand still shows; damaged days count as not showing by themselves. The site never fails because of it.
- **Settings cannot be read**: visitors see the last theme known or the normal look.
- **Saved by an older version**: a site already set to Noel or Tết keeps it after the release.
- **Server in another time zone**: days start and end at midnight in Vietnam.

## Requirements *(mandatory)*

### Functional Requirements

**Looks**

- **FR-001**: The site MUST have a look for eleven occasions, with these suggested days:

  | Occasion | Navbar | On the logo | Falling | Suggested days |
  |---|---|---|---|---|
  | Tết | dark red | mai and đào blossoms | mai, đào | 14 days before to 6 after |
  | 14/2 Valentine's Day | chocolate brown | heart-shaped chocolate with pink icing | chocolates, pink hearts | 13/2 – 14/2 |
  | 8/3 International Women's Day | violet | mimosa, violet | mimosa, violets | 6/3 – 8/3 |
  | 30/4 Reunification Day | red | flag of the National Liberation Front | white doves | 28/4 – 1/5 |
  | 22/6 CLAOJ's birthday | teal | party hat | confetti | 20/6 – 22/6 |
  | 2/9 Independence Day | flag red | gold star | gold stars | 31/8 – 2/9 |
  | 20/10 Vietnamese Women's Day | lotus pink | nón lá | lotus, petals | 18/10 – 20/10 |
  | 31/10 Halloween | night purple | witch hat | pumpkins, bats | 25/10 – 31/10 |
  | 20/11 Vietnamese Teachers' Day | chalkboard green | graduation cap | paper planes, sunflowers | 18/11 – 20/11 |
  | 24/11 Vietnam Culture Day | bronze | Đông Sơn drum | drums, lotus | 22/11 – 24/11 |
  | Noel | dark green | Santa hat | snowflakes | 15/12 – 26/12 |

- **FR-002**: Every look MUST work in light and dark mode and on phones, with text contrast of at least 4.5:1.
- **FR-003**: Colours that carry meaning (verdicts, ratings, warnings, errors, code) MUST NOT change with a theme, and red MUST NOT be the colour of ordinary buttons and links.
- **FR-004**: The 30/4 look MUST be as in User Story 1, scenario 5. Its flag MUST keep red on top, blue below and one upright five-pointed yellow star in the centre. No other star, stripe or symbol of another organization or event may be added.
- **FR-005**: Falling pictures MUST NOT appear on problem, contest, submission and admin pages, in print, or for visitors who ask for reduced motion.
- **FR-006**: While a theme is showing, every visitor, signed in or not, MUST have a button in the navbar that goes in turn through the full theme, the theme without falling pictures, and no theme (navbar, colours, logo and phone browser bar as on any other day). The choice MUST be remembered in their browser, apply to every theme, and never change what others see. The button MUST show the current step and name the next one.

**Choosing the theme**

- **FR-007**: At most one theme MUST show at a time: the one turned on by hand; else the one that shows by itself today, Tết before Valentine's Day; else none.
- **FR-008**: Days MUST be counted in Vietnam time, include the first and the last day, repeat every year, and be allowed to run over New Year.
- **FR-009**: The days of Tết MUST be given as days before and after the first day of the Vietnamese lunar year, 0 to 30 each.
- **FR-010**: The system MUST refuse days that do not exist and days on which two themes would show by themselves, other than Tết with Valentine's Day, in any year for which Tết is known, and MUST then save nothing.
- **FR-011**: A change MUST reach visitors within about a minute, without a new release.
- **FR-012**: On release nothing MUST change for visitors: a theme already on stays on, and no theme shows by itself until an admin says so.

**Admin page**

- **FR-013**: The page MUST show for every theme a preview in its own colours, a switch for "show now", a switch for "show by itself", and its days, filled in with the suggested ones.
- **FR-014**: The page MUST say which theme is showing and why, and confirm each saved change or say why it was refused.
- **FR-015**: Only users with the permission that guards other site settings MUST be able to read or change the themes; each change MUST appear in the audit log.
- **FR-016**: All texts MUST be available in Vietnamese and English, and the page MUST be usable on a phone.

### Key Entities

- **Theme**: one occasion's look: colours, logo decoration, falling pictures. The set is fixed in a release.
- **Theme turned on by hand**: none or one theme, for the whole site.
- **Days of a theme**: first day, last day and whether it shows by itself; for Tết, days before and after.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An admin who has never used the page can turn a theme on or off in under 30 seconds, without typing.
- **SC-002**: Once its days are set, a theme starts and ends on the right day in Vietnam every year through 2040 with no action.
- **SC-003**: Visitors see a change within 2 minutes.
- **SC-004**: All text in every theme has a contrast of at least 4.5:1, in light and dark mode.
- **SC-005**: No page scrolls sideways because of a theme on screens from 320 pixels wide.
- **SC-006**: It is never possible to save settings in which two themes compete for one day, except Tết and Valentine's Day, where Tết always shows.

## Assumptions

Confirmed by the project owner on 2026-12-28:

- The occasions and their dates.
- The 30/4 look: red navbar, blue first and yellow second below it, the small flag instead of the bird on the logo, doves still falling.
- Themes are managed on an admin page, by hand or by a range of days.

Chosen as defaults:

- The suggested days, and that a theme turned on by hand wins over the days.
- Two themes on one day are refused instead of ranked, except Tết and Valentine's Day (see Clarifications).
- 2/9 and Tết may look alike (red and gold); their decorations differ.

Out of scope:

- Creating or drawing new themes on the admin page.
- Different themes for different visitors, or a visitor choosing which theme to see. A visitor can only see less of the current one (FR-006).
- Keeping a visitor's choice in their account, for all their devices.
- Greetings, banners or sounds.

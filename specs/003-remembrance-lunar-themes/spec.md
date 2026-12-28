# Feature Specification: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

**Feature Branch**: none, work happens on `main`

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "in site theme, add ngày thương binh liệt sĩ 27/7, giỗ tỗ hùng vương, trung thu. Design the corresponding theme. You can ask me for options"

This adds three occasions to the eleven in `specs/002-occasion-themes/spec.md`. Everything said there about looks, the visitor's button and the theme schedule page also holds for the new ones, unless this spec says otherwise. One thing changes for all fourteen themes: which of them people using the site in English see (User Story 4).

## Clarifications

### Session 2026-12-29

- Q: Which look should 27/7 have? → A: Candlelight: deep night green navbar, thin candle-gold line, a lit candle with a white lotus on the logo. Nothing falls on any page.
- Q: Which look should Giỗ Tổ Hùng Vương have? → A: Forest green of Nghĩa Lĩnh mountain with a gold line, a golden Lạc bird on the logo, Lạc birds and green leaves falling.
- Q: Which look should Trung Thu have? → A: Full moon night: moonlit indigo navbar with a lantern-coloured line, a star lantern on the logo, star lanterns and small mooncakes falling.
- Q: What happens on days that Giỗ Tổ shares with the 30/4 theme, as on 28/4/2034? → A: Both may be scheduled every year, and Giỗ Tổ shows on the shared days.
- Q: How should an admin decide which themes people using the site in English see? → A: Each of the fourteen themes gets a "Show to English users" switch. English users also get an option on their profile settings page, off by default, that shows them the Vietnamese occasions too. In Vietnamese, all occasions show.
- Q: Should English users see a theme turned on by hand that is switched off for them? → A: No, the same rule applies as for scheduled themes, and the admin page says so next to "Always use".

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The site marks the three occasions (Priority: P1)

A visitor who opens the site during one of the three occasions sees a look made for it. Trung Thu is festive, Giỗ Tổ is dignified, and 27/7 is quiet, as fits a day of remembrance.

**Why this priority**: The looks are the feature. With them alone, an admin can already turn each one on by hand.

**Independent Test**: Choose each of the three themes by hand in turn, and open the home page and a problem page on a computer and a phone, in light and dark mode.

**Acceptance Scenarios**:

1. **Given** the Giỗ Tổ theme is showing, **When** a visitor opens the home page, **Then** the navbar is forest green with a gold line, the logo carries a golden Lạc bird, and Lạc birds and green leaves fall.
2. **Given** the Trung Thu theme is showing, **When** a visitor opens the home page, **Then** the navbar is moonlit indigo with a lantern-coloured line, the logo carries a star lantern, and star lanterns and small mooncakes fall.
3. **Given** the 27/7 theme is showing, **When** a visitor opens any page, **Then** the navbar is deep night green with a thin candle-gold line, the logo carries a lit candle with a white lotus, and nothing falls.
4. **Given** the 27/7 theme is showing, **When** a visitor clicks the theme button again and again, **Then** the site goes between the theme and its normal look, with no step that changes nothing.
5. **Given** the Giỗ Tổ or Trung Thu theme is showing, **When** a visitor opens a problem, contest, submission or admin page, **Then** the colours stay and nothing falls.
6. **Given** a visitor chose the normal look or no falling pictures during an earlier theme, **When** one of the new themes starts, **Then** that choice still holds.

---

### User Story 2 - Lunar occasions follow the calendar by themselves (Priority: P2)

An admin schedules Giỗ Tổ and Trung Thu once, every year. Each year they show on the right days, although those days move in the solar calendar.

**Why this priority**: Without it, an admin has to look up and enter new dates every year. 27/7 needs nothing new here, because its date is fixed.

**Independent Test**: Schedule both themes every year with their suggested days, then compare the days they show on with the date table in this spec.

**Acceptance Scenarios**:

1. **Given** Giỗ Tổ is scheduled every year with its suggested days, **When** it is 14, 15 or 16 April 2027 in Vietnam, **Then** visitors see it, and on 13 and 17 April they do not.
2. **Given** Trung Thu is scheduled every year with its suggested days, **When** the year changes from 2027 to 2028, **Then** its run moves from 10/9 – 15/9/2027 to 28/9 – 3/10/2028 with no action.
3. **Given** a yearly row for Giỗ Tổ or Trung Thu that does not include the festival day, or reaches more than 30 days from it, **When** the admin saves, **Then** nothing is saved, and the message names the row and the festival.
4. **Given** a row for Giỗ Tổ or Trung Thu that is not yearly, **When** the admin saves, **Then** any valid days are accepted, as for every other theme.

---

### User Story 3 - An admin schedules the new themes (Priority: P2)

On the theme schedule page, an admin finds the three new themes with a preview and suggested days, and schedules them beside the others.

**Why this priority**: It is how the themes reach visitors on the right days without anyone switching them.

**Independent Test**: Starting from an empty schedule, add all fourteen themes with "Schedule" and save.

**Acceptance Scenarios**:

1. **Given** the page is open, **Then** the three themes appear in the previews and in every list of themes, in calendar order, each with its name in the admin's language.
2. **Given** an empty schedule, **When** the admin adds all fourteen themes with their suggested days and saves, **Then** the schedule is accepted.
3. **Given** Giỗ Tổ and 30/4 are both scheduled every year with their suggested days, **When** it is 28/4/2034, **Then** visitors see Giỗ Tổ, and from 29/4 to 1/5/2034 they see the 30/4 theme.
4. **Given** a yearly row for Giỗ Tổ or Trung Thu, **Then** the page explains that its days move with the lunar calendar, and until which year the dates are known.
5. **Given** the preview of the 27/7 theme, **Then** it shows no falling pictures and leaves no empty space or broken picture in their place.

---

### User Story 4 - English users see the occasions that suit them (Priority: P2)

Someone using the site in English sees the themes an admin marked for English users. If they also want the Vietnamese occasions, they turn them on in their profile settings.

**Why this priority**: Days such as 27/7 or Giỗ Tổ mean little to many people who use the site in English, but some of them do want to see them.

**Independent Test**: Schedule a theme that is off for English users for today. Open the site in English and in Vietnamese, then turn on the option in the profile settings and open it in English again.

**Acceptance Scenarios**:

1. **Given** a scheduled theme is on today and switched off for English users, **When** someone opens the site in English without having changed the option, **Then** they see the normal look, and someone using Vietnamese sees the theme.
2. **Given** a scheduled theme is on today and switched on for English users, **When** someone opens the site in English, **Then** they see the theme.
3. **Given** a signed-in user turned on "Show Vietnamese occasions" in their profile settings, **When** they use the site in English on any device where they are signed in, **Then** they see every theme on its days, as in Vietnamese.
4. **Given** a user has the option off, **When** they change the language to Vietnamese, **Then** every theme shows on its days, and when they change back to English the option applies again as they left it.
5. **Given** an admin changes the "Show to English users" switch of a theme and saves, **Then** English users see the change within about a minute, and Vietnamese users see no difference.
6. **Given** an admin turned on by hand a theme that is switched off for English users, **When** someone who left the option off opens the site in English, **Then** they see the normal look, and the admin page says next to "Always use" that English users do not see this theme.

### Edge Cases

- **Guest using English**: a guest has no profile settings, so they see only the themes switched on for English users. Changing the language to Vietnamese shows them whichever theme is on.
- **English chosen by the browser**: someone who never picked a language but gets the site in English counts as an English user.
- **Tết and Valentine's Day on one day, in English**: a theme that is hidden from someone does not hide another. If Tết is off for them and Valentine's Day is on, they see Valentine's Day.
- **Normal look chosen with the navbar button**: it still hides every theme, whatever the option says.
- **Saving the option fails**: the page says so and keeps the choice, so that the user can save again. What the site shows does not change until it is saved.
- **Giỗ Tổ close to 30/4**: with the suggested days they share only 28/4/2034 through 2040. If an admin gives Giỗ Tổ more days, it shows on every shared day, 30/4 included.
- **Trung Thu close to 2/9**: in 2033 the festival is on 8/9, so the suggested days start on 3/9, the day after the 2/9 theme ends. A longer run that reaches 2/9 in any known year is refused.
- **Other shared days**: two themes other than Tết with Valentine's Day and Giỗ Tổ with 30/4 are still refused, and the message names both rows.
- **Leap lunar month**: the festival is on the day of the regular third or eighth month, never the leap one.
- **Vietnamese and Chinese calendars differ**: the Vietnamese date counts.
- **After 2040**: the lunar dates are not known. The page says so, and Giỗ Tổ and Trung Thu then show only by hand or on days entered for one year.
- **Reduced motion or print**: nothing falls, as with every theme.
- **27/7 with "no falling pictures" already chosen**: the visitor sees the theme, and the button offers the normal look next.

## Requirements *(mandatory)*

### Functional Requirements

**Looks**

- **FR-001**: The site MUST have a look for three more occasions, fourteen in all:

  | Occasion | Navbar | Line under it | Below the navbar | On the logo | Falling | Suggested days |
  |---|---|---|---|---|---|---|
  | Giỗ Tổ Hùng Vương (10/3 lunar) | forest green | gold | leaf green first, a little gold | golden Lạc bird | Lạc birds, green leaves | 2 days before to the day |
  | 27/7 War Invalids and Martyrs Day | deep night green, almost black | thin, plain candle gold | muted green first, a little candle gold | lit candle with a white lotus | nothing | 25/7 – 27/7 |
  | Trung Thu (15/8 lunar) | moonlit indigo | lantern red and yellow | indigo first, a little moon yellow | star lantern (đèn ông sao) | star lanterns, small mooncakes | 5 days before to the day |

- **FR-002**: The 27/7 look MUST stay solemn: nothing falls or moves on any page, the line under the navbar is one plain colour, and there is no confetti, party or cartoon picture.
- **FR-003**: Noel, Vietnamese Teachers' Day, Giỗ Tổ and 27/7 all have green navbars. Each MUST be told apart from the others at a glance by its shade, line and logo decoration.
- **FR-004**: The star lantern MUST look like a paper lantern, with its frame, ring and handle or tassels, so that it is not taken for the plain gold star of 2/9.
- **FR-005**: Pictures with a right way up (birds, lanterns) MUST NOT turn upside down while falling.
- **FR-006**: The new looks MUST meet the rules of the existing ones: light and dark mode, phones, text contrast of at least 4.5:1, unchanged colours for verdicts, ratings, warnings, errors and code, and no red on ordinary buttons and links.
- **FR-007**: While a theme without falling pictures is showing, the visitor's theme button MUST go between the theme and the normal look only, and MUST NOT erase a visitor's earlier choice before they click.

**Days**

- **FR-008**: A yearly schedule for Giỗ Tổ or Trung Thu MUST keep the same number of days before and after the festival each year, following the Vietnamese lunar calendar. It MUST include the festival day and reach at most 30 days from it on either side.
- **FR-009**: The festival days MUST be these:

  | Year | Giỗ Tổ (10/3 lunar) | Trung Thu (15/8 lunar) |
  |---|---|---|
  | 2027 | 16/4 | 15/9 |
  | 2028 | 4/4 | 3/10 |
  | 2029 | 23/4 | 22/9 |
  | 2030 | 12/4 | 12/9 |
  | 2031 | 1/4 | 1/10 |
  | 2032 | 19/4 | 19/9 |
  | 2033 | 9/4 | 8/9 |
  | 2034 | 28/4 | 26/9 |
  | 2035 | 17/4 | 16/9 |
  | 2036 | 6/4 | 4/10 |
  | 2037 | 24/4 | 24/9 |
  | 2038 | 13/4 | 13/9 |
  | 2039 | 3/4 | 2/10 |
  | 2040 | 20/4 | 20/9 |

- **FR-010**: Giỗ Tổ and the 30/4 theme MUST be allowed to share days, and Giỗ Tổ MUST show on them. Tết with Valentine's Day stays as it is. Every other pair of themes that shares a day, in any year for which the lunar dates are known, MUST still be refused, with nothing saved.
- **FR-011**: The suggested days of all fourteen themes MUST be accepted together as yearly schedules.

**English users**

- **FR-017**: Each of the fourteen themes MUST have a "Show to English users" switch on the theme schedule page, saved with the rest of the schedule. It MUST start on for Valentine's Day, 8/3, CLAOJ's birthday, Halloween and Noel, and off for the nine Vietnamese occasions: Tết, Giỗ Tổ, 30/4, 27/7, 2/9, Trung Thu, 20/10, 20/11 and 24/11.
- **FR-018**: Someone using the site in English MUST see a theme, scheduled or turned on by hand, only if it is switched on for English users or they turned on "Show Vietnamese occasions". Otherwise they MUST see the normal look, or another theme that shares the day (FR-021). The right look MUST be there from the first moment the page appears. One exception: when the option was changed on another device, or the user has just signed in, the open page may correct itself a moment later.
- **FR-019**: The profile settings page MUST have the option "Show Vietnamese occasions" for signed-in users. It MUST be off until the user turns it on, be kept in their account for all their devices, and say that it only matters when the site is in English.
- **FR-020**: Someone using the site in Vietnamese MUST see every theme that is on, scheduled or by hand, whatever the switches and the option say. Changing the language MUST take effect at once and MUST NOT change the saved option.
- **FR-021**: When two themes share a day, the one that shows MUST be chosen among those the visitor may see. A theme turned on by hand that is hidden from a visitor MUST NOT be replaced by a scheduled one: they see the normal look.

**Admin page and release**

- **FR-012**: The theme schedule page MUST offer the three themes wherever it offers the others: choosing by hand, schedule rows, previews and suggested days.
- **FR-013**: The page MUST explain, next to the schedule, that yearly Giỗ Tổ and Trung Thu rows follow the lunar calendar and until which year, and that Giỗ Tổ shows on days it shares with 30/4. When the theme chosen by hand is switched off for English users, the page MUST say so next to that choice.
- **FR-014**: All new texts MUST be available in Vietnamese and English. The Vietnamese names are "Giỗ Tổ Hùng Vương (10/3 âm lịch)", "Thương binh Liệt sĩ (27/7)" and "Tết Trung thu (15/8 âm lịch)".
- **FR-015**: On release nothing MUST change for visitors using Vietnamese. For those using English, Vietnamese occasions stop showing until they turn them on, as FR-017 to FR-019 say. Saved schedules and a theme chosen by hand stay as they are, and none of the new themes shows until an admin says so.
- **FR-016**: Reading and changing the themes MUST need the same permission as today.

### Key Entities

- **Theme**: one occasion's look: colours, logo decoration and falling pictures. A theme may now have no falling pictures.
- **Show to English users**: per theme, whether it shows to English users who did not ask for Vietnamese occasions.
- **Show Vietnamese occasions**: per user account, on or off, off by default. It only has an effect in English.
- **Lunar festival**: a theme whose yearly days are counted from a day in the Vietnamese lunar calendar: Tết, Giỗ Tổ and Trung Thu, with the solar date for each known year.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Once scheduled, Giỗ Tổ and Trung Thu start and end on the right day in Vietnam every year from 2027 through 2040 with no action.
- **SC-002**: An admin can add all fourteen themes with their suggested days and save them in one go, without changing a date.
- **SC-003**: All text in the three themes has a contrast of at least 4.5:1, in light and dark mode.
- **SC-004**: No page scrolls sideways because of a new theme on screens from 320 pixels wide.
- **SC-005**: Shown the navbars of the four green themes without their names, the project owner matches each to its occasion.
- **SC-006**: During the 27/7 theme, no page has a falling or moving decoration.
- **SC-007**: Nothing that visitors using Vietnamese see changes on the day of the release.
- **SC-008**: An English user can turn the Vietnamese occasions on in under 30 seconds from their profile settings, and sees them on the next page they open.

## Assumptions

Confirmed by the project owner on 2026-12-29: the three looks, that Giỗ Tổ shows on days it shares with 30/4, and which themes English users see (see Clarifications).

Chosen as defaults:

- The suggested days. Trung Thu starts 5 days before, because an earlier start would meet the 2/9 theme in 2033.
- Which themes start switched on for English users (FR-017). An admin can change each one.
- The shades below the navbar, which follow the chosen navbar colours.
- The festival dates were worked out with the usual Vietnamese lunar calendar method (UTC+7). It gives the same Tết dates as the site already uses for 2027–2040. The official holiday calendar decides if they ever differ.
- The lunar dates end in 2040, like those of Tết.

Out of scope:

- Changing the looks or suggested days of the eleven existing themes.
- Different themes or days for languages other than by the switches above, or a visitor choosing single themes.
- Greetings, banners, a minute of silence, sounds or pages about the occasions.
- Creating or drawing themes on the admin page.
- Lunar schedules for any other theme.

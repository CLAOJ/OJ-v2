# Feature Specification: Occasion Greetings on Accepted Submissions

**Feature Branch**: `acsfid/occasion-greetings`

**Created**: 2027-01-01

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "For the site themes, let each occasion have, or not have, a special greeting for accepted submissions, such as 'Chúc mừng năm mới' or 'Happy New Year' at Tết, during the time the theme applies. On the page of a submission it replaces the words 'Kết quả đúng' and the default tick. The texts are defaults that people who may change the site theme can edit. Someone who turns the theme off completely does not see the greeting either."

Themes change colours and decorations, but the moment students care about most, an accepted solution, looks the same all year. A greeting there is seen by those who have just solved something, and disturbs nobody else.

**Terms**

- **Theme**, **normal look**: as in specs 002 and 003. A reader can switch between the full theme, the theme without falling pictures, and the normal look.
- **Greeting** ("Câu chúc"): a short line belonging to one theme, in Vietnamese and in English.
- **Verdict badge**: the large badge under the title of a submission's page. For an accepted submission it reads "✓ Kết quả đúng (AC)", called **the usual badge** here.

## Clarifications

### Session 2027-01-01

- Q: Does an older accepted submission show the greeting when it is opened during an occasion? → A: Yes. The day of reading counts, not the day of submitting.
- Q: Who sees it? → A: Everyone who may open the submission.
- Q: Are the texts suggestions, or defaults? → A: Defaults, which people who may change the site theme can edit.
- Q: What does a reader who turned the theme off see? → A: The usual badge.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A solved problem gets a greeting (Priority: P1)

During an occasion, a student opens an accepted submission. Instead of the tick and "Kết quả đúng", the badge shows a small picture of the occasion and its greeting, followed by "(AC)".

**Why this priority**: This is the feature. With the default texts it is complete without any setting.

**Independent Test**: Turn on each theme in turn and open an accepted submission, a wrong one and the list of submissions, in both languages, on a computer and a phone.

**Acceptance Scenarios**:

1. **Given** the Tết theme is showing, **When** a reader in Vietnamese opens an accepted submission, **Then** the badge shows the theme's logo picture and "Chúc mừng năm mới! (AC)", still in the green of an accepted result, and score, tests, time and memory are as always.
2. **Given** the same, **When** a reader in English who sees the theme opens it, **Then** the badge reads "Happy New Year! (AC)".
3. **Given** an accepted submission from an earlier month, **When** it is opened during the occasion, **Then** it shows the greeting; **When** it is opened after the last day, **Then** it shows the usual badge, with nobody having done anything.
4. **Given** a submission that is being judged, **When** it is accepted while the page is open, **Then** the greeting appears with the result, with one short, soft movement of the badge, and without movement for a reader whose device asks for reduced motion.
5. **Given** any result other than accepted, **When** the page is opened during an occasion, **Then** it looks as on any other day.
6. **Given** a submission whose result waits for the end of an exam or contest, or was judged on pretests only, **When** it is opened, **Then** no greeting shows and nothing hints at the hidden result.
7. **Given** a theme is showing, **When** a reader opens a list of submissions, **Then** accepted ones are marked "AC" as always.

---

### User Story 2 - No theme, no greeting (Priority: P1)

A reader who turned the theme off completely sees the usual badge, as on any other day.

**Why this priority**: Turning the theme off is a request for the normal site. A greeting that stays would ignore it.

**Independent Test**: During an occasion, open an accepted submission and go through the three steps of the theme button without reloading; then reload at each step.

**Acceptance Scenarios**:

1. **Given** a reader chose the normal look, **When** they open an accepted submission during an occasion, **Then** they see "✓ Kết quả đúng (AC)" from the first moment, and the greeting does not appear even briefly.
2. **Given** an accepted submission is open with its greeting, **When** the reader switches to the normal look, **Then** the badge becomes the usual one at once, without reloading.
3. **Given** the normal look on an open page, **When** the reader switches the theme on again, **Then** the greeting is back at once.
4. **Given** the theme without falling pictures, **When** the reader opens an accepted submission, **Then** the greeting shows.
5. **Given** a reader in English to whom the current theme is not shown, **When** they open an accepted submission, **Then** they see the usual badge.

---

### User Story 3 - Someone who manages the site theme changes a greeting (Priority: P2)

On the site theme page, each theme's card holds its greeting. The person edits it, sees how it will look, and saves it with the schedule.

**Why this priority**: The defaults work without it, but a school year or an event may need other words, or none.

**Independent Test**: Change one greeting, empty another, save, open accepted submissions under both themes, and bring the defaults back.

**Acceptance Scenarios**:

1. **Given** nobody changed anything, **When** the page is opened, **Then** each card shows the default texts of FR-012, one line for each language.
2. **Given** a card, **When** the person types, **Then** a preview of the badge in the theme's own colours follows, and a counter shows how many characters are left.
3. **Given** a changed text, **When** it is saved, **Then** readers see it within about a minute, at the next page load.
4. **Given** an emptied line, **When** it is saved, **Then** readers in that language see the usual badge, and the card says so.
5. **Given** a changed or emptied text, **When** the person presses "Dùng câu mặc định", **Then** the default is back in the field and applies after saving.
6. **Given** a text that is not allowed or a failed save, **Then** nothing is stored, what was typed stays, and the message names the theme and the language.
7. **Given** a person who may only view the page, **When** they open it, **Then** they can read the greetings but not change them, and the server refuses a change from them.

### Edge Cases

- **Two themes share a day**: the greeting is that of the theme the reader sees.
- **Theme turned on by hand**: its greeting shows, whatever the date.
- **A page left open past midnight**: it keeps the theme and greeting it was loaded with until the next load.
- **27/7, a day of remembrance**: no default greeting. The card says why; a text can still be written.
- **Rows of the schedule removed or changed**: the greetings stay, as they belong to the theme.
- **Only one language filled in**: readers of the other see the usual badge, never the other language.
- **Long greeting on a phone**: it goes onto a second line; nothing is cut off or pushed out of the page.
- **Text with markup or line breaks**: markup is shown as plain characters; line breaks are refused.
- **Stored greeting damaged**: that greeting falls back to its default; the theme and the schedule are not affected.
- **Greeting cannot be loaded**: the usual badge shows and the page works as always.
- **A site theme page opened before the release and saved after it**: greetings stay as they were.
- **An accepted submission is judged again and is no longer accepted**: the badge shows the new result.
- **Two people save at the same time**: as for the schedule today, the last one counts.

## Requirements *(mandatory)*

### Functional Requirements

**What readers see**

- **FR-001**: While a reader sees a theme that has a greeting in their language, the verdict badge of an accepted submission MUST show the theme's logo picture and the greeting in place of the tick and "Kết quả đúng".
- **FR-002**: The badge MUST keep "(AC)" after the greeting and the colour of an accepted result. Everything else on the page MUST stay as it is.
- **FR-003**: Screen readers MUST be given the usual result and then the greeting, and pointing at the badge MUST show the usual result.
- **FR-004**: Whether and which greeting shows MUST follow from the theme the reader sees at the time of reading, not from the date of the submission, and MUST be the same for everyone who may open it.
- **FR-005**: A reader who turned the theme off completely MUST see the usual badge, from the first moment of the page. Switching the theme off or on while the page is open MUST change the badge at once. The theme without falling pictures MUST keep the greeting.
- **FR-006**: If there is no greeting in the reader's language, or the theme is not shown to them, the usual badge MUST show.
- **FR-007**: A greeting MUST NOT show for any other result, for a result that is held back until an exam or contest ends, or for a result on pretests only.
- **FR-008**: Lists of submissions, results of single tests, filters, charts, statistics, exports, the admin area, notifications and the result codes given to other programs MUST NOT change.
- **FR-009**: When the result arrives while the page is open, the badge MAY move once, softly, for less than half a second; not on later loads and not for reduced motion. Nothing MUST fall over or cover the page.

**Setting the greetings**

- **FR-010**: Each theme MUST have at most one greeting per language. It MUST belong to the theme, not to a row of the schedule, and be used every year and also when the theme is turned on by hand.
- **FR-011**: A greeting MUST be plain text on one line, of at most 40 characters, without spaces at its ends. The server MUST refuse anything else and then store nothing.
- **FR-012**: These defaults MUST apply from the release on, wherever nobody has changed or emptied the text:

  | Theme | Vietnamese | English |
  |---|---|---|
  | Tết | Chúc mừng năm mới! | Happy New Year! |
  | 14/2 Valentine's Day | Valentine vui vẻ! | Happy Valentine's Day! |
  | 8/3 International Women's Day | Mừng ngày Quốc tế Phụ nữ! | Happy Women's Day! |
  | Hung Kings' Festival | Con Rồng cháu Tiên | Children of the Dragon and the Fairy |
  | 30/4 Reunification Day | Đất nước trọn niềm vui! | Happy Reunification Day! |
  | 22/6 CLAOJ's birthday | Chúc mừng sinh nhật CLAOJ! | Happy birthday, CLAOJ! |
  | 27/7 War Invalids and Martyrs Day | none | none |
  | 2/9 Independence Day | Chúc mừng Quốc khánh 2/9! | Happy Independence Day! |
  | Mid-Autumn Festival | Tặng bạn một chiếc bánh! | A mooncake for you! |
  | 20/10 Vietnamese Women's Day | Mừng ngày Phụ nữ Việt Nam! | Happy Vietnamese Women's Day! |
  | 31/10 Halloween | Halloween vui vẻ! | Happy Halloween! |
  | 20/11 Vietnamese Teachers' Day | Điểm 10 gửi thầy cô! | A perfect 10 for our teachers! |
  | 24/11 Vietnam Culture Day | Tự hào văn hóa Việt Nam! | Celebrating Vietnamese culture! |
  | Noel | Giáng sinh an lành! | Merry Christmas! |

- **FR-013**: An emptied text MUST mean "no greeting" in that language and stay so. The default MUST be one press away. A default that nobody changed MUST follow a later release that improves it.
- **FR-014**: The greetings MUST be edited in the cards of the themes on the site theme page, whose section is renamed "Theme và câu chúc", each with a live preview in the theme's colours and a counter. They MUST be saved with the schedule by one button that can be reached from the cards.
- **FR-015**: Only people who may change the site theme MUST be able to change greetings. People who may only view that page MUST see them read-only.
- **FR-016**: A change MUST reach readers within about a minute, at the next page load, without a release.
- **FR-017**: A greeting that is damaged or cannot be loaded MUST NOT affect the theme, the schedule or the page of the submission.
- **FR-018**: All texts MUST be in Vietnamese and English, and badge and cards MUST work at 375 px width, in light and dark, by keyboard and with a screen reader.
- **FR-019**: Automated tests MUST cover FR-005 to FR-008 and FR-011 to FR-015.

### Key Entities

- **Greeting**: theme, language and text. Its state is default, changed or emptied.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For every theme, language and step of the theme button, the badge shows exactly what FR-001, FR-005, FR-006 and FR-012 say.
- **SC-002**: On the day after the last day of a theme, no page loaded that day shows its greeting, without any action.
- **SC-003**: A person who manages the site theme changes a greeting in both languages in under 30 seconds after opening the page.
- **SC-004**: A reader who does not know the feature names the result of a submission correctly from the badge alone.
- **SC-005**: In no exam or contest with held results does the page of a submission differ between an accepted and a wrong one because of a greeting.

## Assumptions

- "(AC)" stays and lists keep "AC". Both were proposed to the user together with the texts and not objected to.
- The English texts were proposed with the confirmed Vietnamese ones and can be changed on the site theme page.
- The picture is the one each theme already has on the site's logo; no new pictures are needed.
- The days, the rules for shared days and the choice of readers in English are those of specs 002 and 003 and do not change.
- Out of scope: several greetings per theme or at random, greetings for the first solution, for contests, for other results, by organization or by user.

# Feature Specification: Select Boxes and Checker Settings

**Feature Branch**: `acsfid/select-and-checker`, on top of `acsfid/polygon-import` (spec 019)

**Created**: 2027-01-02

**Status**: Draft; the choices in it were made by the user on 2027-01-02

**Input**: User description (Vietnamese, condensed): "Improve the interface of the checker settings, with select boxes for the type and the language of the checker. Improve the select boxes of the site: today the select lists look very bad and have no effects." Then, on [polygon-import-input.md](../polygon-import-input.md): "Checker A; select boxes A (not necessarily redrawn; one kind of select from a template on the web may be used, and if that is not good, make our own)."

Setters choose a checker by names such as `rstripped`, and give its language and kind by typing JSON from memory. A typing mistake shows only when solutions end in a system error. On the whole site about 90 select boxes come in several shapes, and their lists are drawn by the operating system: no colours of the site, no dark mode, no effect.

**Terms**

- **Select box**: a field that opens a list to choose one value from. **List**: what it opens.
- **Checker type** ("Loại checker"): how output is compared, a built-in comparison or the setter's own program.
- **Checker kind** ("Kiểu checker"): the convention by which the setter's program is run and gives its verdict: testlib (Polygon), default, themis, cms, coci, peg.
- **Advanced box** ("Nâng cao"): the folded field with all options as JSON.
- **Unknown option**: one in the JSON that no field stands for.

## Clarifications

### Session 2027-01-02

- Q: Does the JSON field stay? → A: Yes, folded under "Nâng cao" and always in step with the fields.
- Q: How are the select boxes renewed? → A: One kind for the whole site. A ready template from the web may be used; only if none fits is one made here.
- Q: Does this change how the sample code is edited and saved? → A: No. The user added it and took it out again on the same day.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Setting a checker without typing code (Priority: P1)

A setter with a Polygon checker chooses "Chương trình của bạn", C++17 and testlib from lists, adds the file and saves.

**Why this priority**: a wrong setting breaks every submission of a problem, and it is the first request.

**Independent Test**: Set every checker type, language and kind once without opening the advanced box, and judge a right and a wrong solution for the setter's own program and a comparison of real numbers.

**Acceptance Scenarios**:

1. **Given** the checker settings, **Then** the types stand in groups, "So sánh có sẵn", "So sánh số thực" and "Chương trình của bạn", each with a name that says what it does, its technical name beside it, and a sentence on the chosen one.
2. **Given** "Chương trình của bạn", **Then** language and kind are select boxes, and the file field stands with them.
3. **Given** a chosen file ending in `.py`, **Then** the language is Python and cannot be changed, and kind is not asked.
4. **Given** a chosen file whose ending does not fit the chosen language, **Then** the language changes to one that fits, and the page says so.
5. **Given** a comparison of real numbers, **Then** the number of decimal places has a field of its own, with 6 when nothing is set; "sorted" offers lines or words; "identical" offers whether wrong spacing is named.
6. **Given** an interactor, **Then** language and kind are chosen in the same way.
7. **Given** nothing changed, **Then** the save button is inactive; **Given** unsaved changes, **When** the setter leaves the problem, **Then** they are asked, as in the other parts.

---

### User Story 2 - One good-looking select box everywhere (Priority: P1)

Anyone who opens a select box sees a list in the colours of the site, with the present choice marked, that opens with a short effect.

**Why this priority**: it is the second request and touches every visitor.

**Independent Test**: Open every select box of the site, in light and dark mode, at 375 and 1440 px, with a mouse, a finger and the keyboard only.

**Acceptance Scenarios**:

1. **Given** any select box, **Then** box and list have the colours, corners and type of the site, in light and dark mode.
2. **Given** an open list, **Then** the present choice has a mark besides its colour, and the entry under the pointer or the keyboard is highlighted.
3. **Given** a list opens or closes, **Then** this is visible as a movement of at most 200 ms; **Given** the visitor asked their device for less motion, **Then** there is none.
4. **Given** a box near the lower edge of the screen or inside a window or a scrolling table, **Then** the whole list can be reached and is not cut off.
5. **Given** a keyboard, **Then** the box can be reached, opened, searched by the first letters, chosen from and closed, and the focus returns to it.
6. **Given** a screen reader, **Then** it says the name of the field, the value, and where one is in the list.
7. **Given** a phone, **Then** box and entries are at least 44 px high, and the page does not zoom in when the box is touched.
8. **Given** a box that is disabled or in error, **Then** that is visible, and the error is tied to the field.

---

### User Story 3 - Nobody loses an old setting (Priority: P2)

A setter opens a problem whose checker was set years ago with an option that no field stands for. It is still there after they change something else.

**Why this priority**: it protects problems that work today.

**Independent Test**: Open and save problems with every combination found in real data, and compare what judges read before and after.

**Acceptance Scenarios**:

1. **Given** options that fields stand for, **When** the advanced box is opened, **Then** it shows them; a change on either side appears on the other at once.
2. **Given** unknown options, **Then** the page says that there are some under "Nâng cao", and saving keeps them.
3. **Given** text in the advanced box that is not valid, **Then** the page says so at the field, the other fields keep their last values, and saving is not possible.
4. **Given** a change of the checker type, **Then** options that the new type does not use are left out; changing back before saving brings them back.

### Edge Cases

- A value that is stored and no longer offered, such as an old language: shown as chosen with "(không còn hỗ trợ)", kept until another is chosen.
- A list that is still loading or is empty: the box says so and does not open.
- Lists with groups, such as places of an exam or editor themes: groups stay visible.
- Lists with very long entries: cut in the box, whole in the list.
- Boxes that add to a choice of several, such as allowed languages: same look, and the list stays usable for adding several in a row.
- A form sent before the script of the page has loaded: nothing wrong is stored.
- An administrator of an organization: is offered only what they may use, as today.
- A browser that cannot draw the list: the list of the system opens, and choosing works.

## Requirements *(mandatory)*

### Functional Requirements

**Checker settings**

- **FR-001**: Checker type, language and kind, and language and kind of an interactor, MUST be select boxes with names a setter understands in Vietnamese and English.
- **FR-002**: Only languages that the site's judges can use for such a program MUST be offered, and only those that fit the chosen file.
- **FR-003**: Each option that a built-in type takes MUST have a field of its own, shown only for that type, and MUST be checked before saving: decimal places are a whole number from 0 to 18.
- **FR-004**: The advanced box MUST be folded, MUST be in step with the fields in both directions, and MUST NOT be needed for anything FR-001 to FR-003 cover.
- **FR-005**: Unknown options MUST be kept when saving and MUST be announced on the page.
- **FR-006**: Opening and saving a problem without a change MUST NOT change what the judges read.
- **FR-007**: The server MUST remain the one that decides which types, languages, kinds and options are allowed, and for whom.
- **FR-008**: A checker or interactor that came with a package (spec 019) has its header files in it, and MUST stay as it is when the settings are saved.

**Select boxes**

- **FR-009**: Every select box of the site MUST be of one kind, with the same look and behaviour; no page MAY have its own.
- **FR-010**: Box and list MUST follow light and dark mode, and text MUST have a contrast of at least 4.5 to 1.
- **FR-011**: The present choice MUST be marked by more than colour, and the highlighted entry MUST be visible.
- **FR-012**: Opening and closing MUST have an effect of at most 200 ms, and none when the visitor asked for less motion.
- **FR-013**: Every select box MUST work with the keyboard alone and with a screen reader, and MUST keep its label and error text.
- **FR-014**: On phones, box and entries MUST be at least 44 px high.
- **FR-015**: Every select box MUST offer the same values, start with the same choice and have the same effect as before.
- **FR-016**: A new box that does not use the common kind MUST be caught by the project's checks.

### Key Entities

- **Checker setting**: type, language, kind, options, unknown options, file.
- **Select box**: label, values in groups or not, choice, placeholder, states (disabled, in error, loading).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A setter sets a testlib checker for a new problem in at most four choices besides picking the file, without typing.
- **SC-002**: Every checker setting of the existing problems is the same for the judges after opening and saving without a change.
- **SC-003**: All of about 90 select boxes of the site use the one kind, and none remains outside it.
- **SC-004**: Every select box can be used from start to end with the keyboard alone.
- **SC-005**: In current Chrome, Edge and Safari, on computers and phones, lists show the look of the site; in any other current browser choosing works.
- **SC-006**: Pages with select boxes do not open noticeably later: at most 100 ms more on a mid-range phone.

## Assumptions

- The plan compares ready select templates with redrawing the browser's own box, by keyboard use, phones, size and the work for 90 places, and picks one. A new outside library is allowed if its licence permits it.
- Search inside long lists is not part of this; a box can still be searched by first letters.
- Pickers that search on the server (people, problems) and menus that start an action are not select boxes and stay as they are.
- The judges themselves, and what each checker does, do not change.
- Out of scope: editing, saving and judging the sample code and the check codes. They stay as they are.

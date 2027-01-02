# Feature Specification: Select Boxes, Checker Settings, Judging Again after Tests Change, and PDF Statements

**Feature Branch**: `acsfid/select-and-checker`, from `main` with spec 019

**Created**: 2027-01-02

**Status**: Draft; the choices in it were made by the user on 2027-01-02

**Input**: User description (Vietnamese, condensed): "Improve the interface of the checker settings, with select boxes for the type and the language of the checker. Improve the select boxes of the site: today the select lists look very bad and have no effects." Then, on [polygon-import-input.md](../polygon-import-input.md): "Checker A; select boxes A (not necessarily redrawn; one kind of select from a template on the web may be used, and if that is not good, make our own)."

Added by the user on 2027-01-02, condensed: "When the set of tests is changed and saved, the sample code has to be run again and verified; otherwise there is a warning."

Added by the user on 2027-01-02, condensed: "Repair how a statement is given as a PDF. A box to tick now and a file to upload later is very inconvenient."

Setters choose a checker by names such as `rstripped`, and give its language and kind by typing JSON from memory. A typing mistake shows only when solutions end in a system error. On the whole site 95 select boxes come in several shapes, and their lists are drawn by the operating system: no colours of the site, no dark mode, no effect.

**Terms**

- **Select box**: a field that opens a list to choose one value from. **List**: what it opens.
- **Checker type** ("Loại checker"): how output is compared, a built-in comparison or the setter's own program.
- **Checker kind** ("Kiểu checker"): the convention by which the setter's program is run and gives its verdict: testlib (Polygon), default, themis, cms, coci, peg.
- **Advanced box** ("Nâng cao"): the folded field with all options as JSON.
- **Unknown option**: one in the JSON that no field stands for.
- **Sample code** ("Code mẫu"): the setter's right solution. **Check code**: a code with an expected result, such as too slow.
- **Change of the tests**: adding, replacing, deleting or reordering tests, changing their content or points, and saving the checker or grader.

## Clarifications

### Session 2027-01-02

- Q: Does the JSON field stay? → A: Yes, folded under "Nâng cao" and always in step with the fields.
- Q: How are the select boxes renewed? → A: One kind for the whole site. A ready template from the web may be used; only if none fits is one made here.
- Q: Does this change how the sample code is edited and saved? → A: No. The user added it and took it out again on the same day.
- Q: What happens when the tests change after the sample code was judged? → A: The sample code has to be judged again. Until it is and passes, a warning stays. The setter starts it with one press; it does not start by itself, because tests are often changed several times in a row.
- Q: The sample code passes again, but a check code does not do what is expected. What happens to the warning? → A: The warning about judging again goes away, and one of its own names the check codes concerned.
- Q: How is a PDF statement given? → A: At the top of the statement the setter chooses "Soạn trên web" or "File PDF". The file is chosen or dropped there, also for a new problem, and is sent with "Tạo bài và tiếp tục" or "Lưu".
- Q: May a problem with a PDF also have text? → A: Yes, if the setter wants, folded under the PDF: examples and notes.
- Q: What happens to the field for the address of a PDF? → A: It moves under "Nâng cao" there, for site staff as today.
- Q: Is a PDF turned into Markdown? → A: No. It was looked into and left out by the user.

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
5. **Given** a comparison of real numbers, **Then** the number of decimal places has a field of its own, with 6 when nothing is set; "sorted" offers lines or words; "identical" offers whether wrong spacing is named; "rstripped" offers to ignore empty lines.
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

### User Story 4 - Judging the sample code again after the tests changed (Priority: P1)

A setter replaces tests of a problem whose sample code had passed. The page says at once that the result no longer counts, and one press judges the code again.

**Why this priority**: wrong new tests otherwise show only when contestants fail. Today the strip at the top says that something changed, but the setter has to go to another part and press there.

**Independent Test**: With a passed sample code, make each kind of change of the tests, read the warning, judge again from it, and do so once with a right and once with a wrong test.

**Acceptance Scenarios**:

1. **Given** a sample code that passed, **When** a change of the tests is saved, **Then** the warning says at once, without loading the page again, that the tests changed and the sample code has to be judged again, and the part "Code mẫu" no longer shows "Đạt".
2. **Given** this warning, **Then** it has the button "Chấm lại", which judges the sample code and all check codes without leaving the part that is open.
3. **Given** judging runs, **Then** the warning says so. **When** all codes do what is expected, **Then** it goes away. **When** the sample code does not pass, **Then** the warning names the result and leads to the code. **When** the sample code passes and a check code does not do what is expected, **Then** another warning takes its place, which names these check codes and leads to them.
4. **Given** the setter does not judge again, **Then** the warning stays on every part of the problem, also after leaving and coming back.
5. **Given** the warning, **When** the setter makes the problem public, **Then** they are asked once, with the reason. A public problem stays public and shows the warning to its editors only.
6. **Given** a problem without a sample code, **Then** the present warning about that stays, without "Chấm lại".

### User Story 5 - Giving the statement as a PDF in one go (Priority: P1)

A setter has the statement as a PDF. They type the name, choose "File PDF", drop the file, see its pages and create the problem. The statement is there.

**Why this priority**: today it takes a tick, a created problem, another page, a folded section and two more presses, and a new file can only come after the old one was deleted, so that solvers of a public problem see none meanwhile.

**Independent Test**: Create a problem from a PDF; replace the file of a public problem; go back to written text; and do each once with the connection cut during the upload.

**Acceptance Scenarios**:

1. **Given** a new problem, **Then** the statement starts with the choice "Soạn trên web" or "File PDF", and there is no box to tick.
2. **Given** "File PDF", **Then** the boxes for writing make room for a field to choose or drop one file. **When** a file is chosen, **Then** its name, size and pages are shown, with "Thay file" and "Bỏ file".
3. **Given** a chosen file, **When** the setter presses "Tạo bài và tiếp tục", **Then** the problem is made with its PDF, and the next part opens.
4. **Given** the problem was made and the upload failed, **Then** the page says both, keeps the file, and offers to send it again without typing anything again.
5. **Given** a problem with a PDF, **When** the setter chooses another file and saves, **Then** the new one takes the place of the old one, and at no moment is there none.
6. **Given** text that was typed, **When** the setter changes between the two kinds, **Then** nothing typed or chosen is lost before saving.
7. **Given** "File PDF", **Then** "Ví dụ và ghi chú thêm" is folded under the file and not required; what it holds is shown to solvers with the PDF, as today.
8. **Given** a problem with a PDF, **When** the setter chooses "Soạn trên web", **Then** the page says that the PDF goes away with saving, and saving needs written text.
9. **Given** a file that is no PDF or too large, **Then** the page says so as soon as it is chosen.

### Edge Cases

- A problem that has a PDF and text today opens with "File PDF", with both unchanged, and the folded part says that there is text.
- Only the PDF was changed: "Lưu" is active, and leaving the page asks first.
- Saving the other fields works and the upload fails, or the other way round: the page says which, and "Lưu" sends only what is missing.
- A PDF with a password, or one that the browser cannot draw: it can still be used, and the page says that there is no preview.
- Who may create a problem but not edit it gets only "Soạn trên web", as today.
- Full-markup problems, problems of an organization and drafts of a suggester: the same choice, within what each may do today.
- Tests change while the sample code is being judged: the result of that run does not count, and the warning stays.
- Several changes in a row: one warning, and one judging at the end is enough.
- A change that is undone, so that tests and checker are as they were when the code was judged: the old result counts again.
- All tests are deleted: the missing tests are what the page speaks of; "Chấm lại" is not offered.
- The changed tests were saved but could not be handed to the judges: the old result does not count; "Chấm lại" hands them over first, and says so when that fails.
- No judge is free or judging cannot start: the page says so, and the warning stays.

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

**Judging again after the tests changed**

- **FR-017**: After every change of the tests, a result of the sample code or a check code from before MUST NOT be shown as valid anywhere: not in the bar of parts, the strip at the top, the check before publishing or the list of problems.
- **FR-018**: The warning MUST appear as soon as the change is saved, and MUST stay until the sample code passes with the present tests.
- **FR-019**: The warning MUST offer "Chấm lại" in place, for the sample code and all check codes together. Who may press it is who may judge them today.
- **FR-020**: The warning MUST NOT prevent saving or publishing; publishing MUST ask once. It MUST reach only those who may edit the problem.
- **FR-021**: When the sample code passes and check codes do not do what is expected, a warning of its own MUST name them, under the same rules as FR-020.

**PDF statement**

- **FR-022**: The kind of statement MUST be one choice at the top of the statement, the same for a new and an existing problem, and it MUST start with the kind the problem has.
- **FR-023**: Creating a problem with a PDF MUST take no more steps than creating one with text. A problem whose upload failed MUST stay, hidden, and MUST NOT count as having a statement.
- **FR-024**: Replacing a PDF MUST NOT leave the problem without one at any moment, and a failed upload MUST leave the old one in place.
- **FR-025**: A PDF MUST be changed and removed only by saving, and unsaved changes of it MUST be treated like those of every other field.
- **FR-026**: The chosen file MUST be checked for kind and size before it is sent, and the server MUST check both again.
- **FR-027**: A PDF and text together MUST stay possible, and no present problem MAY lose either.
- **FR-028**: The field for the address of a PDF MUST be under "Nâng cao", for those who have it today.

### Key Entities

- **Checker setting**: type, language, kind, options, unknown options, file.
- **Statement**: written text, a PDF, or a PDF with text.
- **Select box**: label, values in groups or not, choice, placeholder, states (disabled, in error, loading).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A setter sets a testlib checker for a new problem in at most four choices besides picking the file, without typing.
- **SC-002**: Every checker setting of the existing problems is the same for the judges after opening and saving without a change.
- **SC-003**: All 95 select boxes of the site use the one kind, and none remains outside it.
- **SC-004**: Every select box can be used from start to end with the keyboard alone.
- **SC-005**: In current Chrome, Edge and Safari, on computers and phones, lists show the look of the site; in any other current browser choosing works.
- **SC-006**: Pages with select boxes do not open noticeably later: at most 100 ms more on a mid-range phone.
- **SC-007**: After any change of the tests, a setter has the sample code judged again with one press from where they are.
- **SC-008**: In no case does a page show "Đạt" for a sample code that was not judged with the present tests.
- **SC-009**: A setter makes a problem from a PDF on one page, with one press after choosing the file.
- **SC-010**: While the PDF of a public problem is replaced, every request for the statement gets the old or the new one.

## Assumptions

- The plan compares ready select templates with redrawing the browser's own box, by keyboard use, phones, size and the work for 95 places, and picks one. A new outside library is allowed if its licence permits it.
- Search inside long lists is not part of this; a box can still be searched by first letters.
- Turning a PDF into text or Markdown is out of scope.
- Pickers that search on the server (people, problems) and menus that start an action are not select boxes and stay as they are.
- The judges themselves, and what each checker does, do not change.
- Out of scope: how the sample code and the check codes themselves are edited and saved. That stays as it is.
- A result already counts as outdated after such a change (spec 018, FR-018 and FR-020). New are the button in the warning, the check codes judged with it, and the proof for every kind of change.

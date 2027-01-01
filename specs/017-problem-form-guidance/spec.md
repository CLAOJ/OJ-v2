# Feature Specification: Problem Forms That Explain Themselves

**Feature Branch**: `acsfid/problem-form-guidance`, on top of `acsfid/exact-problem-data` (spec 016)

**Created**: 2027-01-02

**Status**: Draft

**Input**: User description (Vietnamese, condensed): second of three phases from the review of 2027-01-01: "6B, 7B, 9A, and state clearly that this is the limit of that language only (not needed for C++); for the small ones, A."

The review found that a problem could be created under a code whose page then cannot be opened ("a/b"), or whose code ended in a server error for being too long; that saving a long form can fail with nothing but a short message in a corner; that solvers in Python are graded with another time limit than the one they read; and that the test data page promises drag and drop that does not exist, refuses tests with an empty answer, reports success without emptying a file, and offers no way to change the order of tests.

**Terms**

- **Setter**, **subtask**: as in spec 016.
- **Code rule**: what a changed code must already satisfy: only letters without accents, digits and `_`, at most 28 characters, not taken, and no files of a deleted problem under it.
- **Own limit**: the time and memory that one problem gives to one language instead of the problem's general limits.

## Clarifications

### Session 2027-01-01

- Q: Which rule do new codes follow? → A: The same as renamed ones, with the error at the field and a code suggested from the name.
- Q: How are errors shown? → A: In the user's language under each field, and as a list at the top of the page.
- Q: What does a solver see about the limit of a language? → A: The limit of the chosen language, clearly named as that language's own. C++ needs no such remark.
- Q: And the small problems? → A: Allow empty input or output, really empty a file, real drag and drop, a way to reorder tests, and creating without a text when a PDF will follow.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Errors that can be found and fixed (Priority: P1)

A setter presses save on the long problem form. If something is wrong, a list at the top names each field, a press on an entry goes there, and the field says what to do.

**Why this priority**: a form that refuses without showing where costs setters the most time, and it happens on every problem.

**Independent Test**: Save a new problem with an empty name, a code with a space and a time of 90 seconds; then one that only the server can refuse.

**Acceptance Scenarios**:

1. **Given** three wrong fields, **When** the setter saves, **Then** nothing is sent, a list of the three appears at the top, in view and read out by a screen reader, and each field has its message.
2. **Given** that list, **When** the setter presses an entry, **Then** its field is in view and has the cursor; **When** it is corrected, **Then** its message and its entry go.
3. **Given** a code that another problem has, **When** the setter saves, **Then** the refusal stands at the code field and in the list, in the language of the page, and everything typed stays.
4. **Given** a refusal that belongs to no field, **Then** it stands in the list alone.
5. **Given** a name of more than 100 characters, **Then** it is refused at its field, not with a server error.

---

### User Story 2 - A code that works (Priority: P1)

A setter types the name of a new problem, and a fitting code appears. They may change it; one that cannot work is refused at once.

**Why this priority**: a wrong code makes a problem that nobody can open, and a code is hard to change once it is used.

**Independent Test**: Create problems named "Tổng hai số", "Đường đi ngắn nhất trên đồ thị có trọng số" and "你好"; then try "a/b", 29 characters, and the code of a deleted problem.

**Acceptance Scenarios**:

1. **Given** an untouched code, **When** the setter types "Đường đi", **Then** the code becomes `duong_di`.
2. **Given** a code the setter typed, **When** the name changes, **Then** the code stays; **When** the code is emptied, **Then** suggestions start again.
3. **Given** an organization whose codes start with a prefix, **Then** the suggestion starts with it.
4. **Given** a name without any usable letter, **Then** there is no suggestion and the field stays empty.
5. **Given** a code against the rule, sent in any way that makes a new problem, **Then** it is refused with the reason and nothing is stored.
6. **Given** an older problem whose code breaks the rule, **When** other fields are saved, **Then** it is saved as before.

---

### User Story 3 - Solvers see the limit that applies to them (Priority: P1)

A solver chooses Python for a problem that gives Python 2.5 seconds. Next to the choice the page says so, and that it is for Python 3 only.

**Why this priority**: solvers give up on, or wrongly tune, solutions because they read a limit that is not theirs.

**Independent Test**: Give a problem own limits for Python 3 and C++17, and switch through the languages on a phone and a computer.

**Acceptance Scenarios**:

1. **Given** an own limit for Python 3, **When** it is chosen, **Then** the page shows "2.5 giây · 512 MB" and "Giới hạn riêng cho Python 3" at the choice of language, before submitting.
2. **Given** a language without an own limit, **When** it is chosen, **Then** nothing is added and the general limits apply.
3. **Given** an own limit for a C++ version, **When** it is chosen, **Then** the numbers show without that remark.
4. **Given** the own limits cannot be loaded, **Then** the page works as always and claims nothing about them.

---

### User Story 4 - Test data without surprises (Priority: P2)

A setter drops files on the upload box, adds tests whose input or answer is empty, empties a file, and puts tests in another order.

**Why this priority**: each has a workaround, but each has misled setters.

**Independent Test**: On one problem with two subtasks and a loose test, do each of these and submit to a real judge afterwards.

**Acceptance Scenarios**:

1. **Given** files chosen on a computer, **When** they are dropped on the box, **Then** the same happens as when they are picked, including the question before all tests are replaced.
2. **Given** a file of another kind, **When** it is dropped, **Then** it is refused with the kinds that work, and the browser does not leave the page.
3. **Given** a test whose input is empty and whose output is "1", or the other way round, **When** it is added, **Then** it is stored and graded. **Given** both empty, **Then** it is refused.
4. **Given** an output "3", **When** the setter empties and saves it, **Then** it is empty when opened again and for the judges.
5. **Given** the setter chooses to reorder, **When** they move a test or a whole subtask by a place or to a numbered place and save, **Then** the list and the judges have the new order, and each subtask needs the same subtasks as before.
6. **Given** a move that puts a subtask before one it needs, **When** it is saved, **Then** it is refused, naming the reason, and the order on the page stays for correction.
7. **Given** another setter added or deleted tests meanwhile, **When** the order is saved, **Then** it is refused and the page asks to load the tests again.

---

### User Story 5 - A problem whose statement is a PDF (Priority: P2)

A setter says that the statement is a PDF, creates the problem without a text, and is taken to the place to upload it.

**Why this priority**: setters type a dummy text today, which then stays above the PDF.

**Independent Test**: Create a problem with this choice, upload the PDF, and open the problem as a solver.

**Acceptance Scenarios**:

1. **Given** a new problem with the choice "Đề bài là file PDF", **When** it is created with an empty text, **Then** it is stored hidden and the setter lands at the PDF upload.
2. **Given** the same choice and "public" ticked, **Then** the form says that it can be published once the PDF is there, and the server refuses a public problem with neither text nor PDF.
3. **Given** an empty text without that choice, **Then** it is refused at the field as today.

### Edge Cases

- **Suggested code is taken**: it is refused at the field on saving; no number is added silently.
- **Files already under the code**: refused, except for a problem managed by hand, whose files may be there first.
- **Long name**: the suggestion is cut at 28 characters, at the end of a word where possible.
- **Copy of a problem**: the code follows the rule, and a refusal stands in the dialog, which stays open.
- **Import of a package**: its code follows the same rule; a code of 29 to 32 characters that could be imported before is now refused with the reason.
- **Leading `_` or digit**: allowed, as for renamed codes.
- **Own limit equal to the general one**: shown like any own limit.
- **Contest and exam pages**, where the problem is solved on the same page: own limits show there too.
- **An input of spaces or line breaks only**: counts as content.
- **Start and end lines of subtasks**: never moved alone; a test does not leave or enter a subtask by reordering.
- **One test or one block**: reordering is not offered.
- **Leaving with an unsaved order**: nothing is changed.
- **Dropping during an upload**: ignored.
- **Organization administrators and suggesters**: the same rules; their size limits stay.

## Requirements *(mandatory)*

### Functional Requirements

**Errors of the form**

- **FR-001**: When saving finds errors, the form MUST show a list of all of them at its top, move the focus there, and show each message at its field, tied to it for screen readers. Each entry MUST lead to its field.
- **FR-002**: A message MUST disappear from field and list when the field is corrected.
- **FR-003**: A refusal by the server MUST be shown in the same way, at its field if it has one. Refusals about the code, name, limits, statement, PDF address, source and image address MUST have a field, and a text in both languages.
- **FR-004**: Names over 100 characters MUST be refused with the reason, never with a server error.

**Codes**

- **FR-005**: The server MUST hold every new problem to the code rule: by staff, for an organization, suggested, imported, or copied from another. Existing codes MUST stay usable.
- **FR-006**: The form MUST suggest a code from the name as long as the setter has not typed one: accents dropped, `đ` as `d`, lower case, everything else as single `_`, the prefix of the organization first, at most 28 characters.

**Limits for solvers**

- **FR-007**: Where a solver chooses a language, the page MUST show that language's own limits if it has any, before submitting, on every width.
- **FR-008**: For other languages than C++ it MUST say that they are for that language only. For C++ it MUST show the numbers without the remark.
- **FR-009**: Own limits MUST be visible only to people who may see the problem. Failing to load them MUST NOT affect the page.

**Test data**

- **FR-010**: Files dropped on the upload box MUST be handled like picked ones. Files of other kinds MUST be refused with the accepted kinds.
- **FR-011**: A test MUST be accepted with an empty input or an empty output, but not both.
- **FR-012**: Saving an emptied input or output MUST empty it, for the judges too.
- **FR-013**: Setters MUST be able to reorder loose tests and subtasks among each other, and tests inside their subtask, by one place and to a numbered place, by keyboard and on a phone, and to save or discard the new order as a whole. After each move the focus MUST stay on the moved item and a screen reader MUST hear its new place.
- **FR-014**: After reordering, each subtask MUST need the same subtasks as before. An order in which one comes before a subtask it needs, or that does not match the tests of the problem any more, MUST be refused without changing anything.

**PDF**

- **FR-015**: A problem MUST be creatable without a text when the setter says that a PDF will follow; it is then hidden, and the setter is taken to the PDF upload.
- **FR-016**: The server MUST refuse to create a problem without text and PDF unless it is told so, and never as public. Hidden drafts made from a package or an accepted suggestion are not affected: their notes already name what is missing.

**General**

- **FR-017**: All texts MUST be in Vietnamese and English and work at 375 px width, in light and dark, and by keyboard.
- **FR-018**: Each of FR-001 to FR-016 MUST be covered by an automated test. FR-011, FR-012 and FR-014 MUST also be tried with a real judge.

### Key Entities

- **Form error**: a field, or none, and a text.
- **Own limit**: problem, language, time, memory.
- **Order of tests**: loose tests and subtasks in sequence, and the tests inside each subtask.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For every refusal named in FR-003, a setter reaches the field with one press after saving.
- **SC-002**: No problem can be created that its own address does not open.
- **SC-003**: For every language of a problem, the limit shown next to the choice is the one the judge applies, or none is shown and the general one applies.
- **SC-004**: The last test of 100 becomes the first with at most three actions and one save.
- **SC-005**: After any change of test data that reports success, opening the test again shows exactly what was saved.

## Assumptions

- "C++" means every version of C++ on the site.
- Reordering is done with buttons and a number for the place, which also work on phones and by keyboard; dragging rows is not part of this phase.
- New problems also refuse a code under which files of a deleted problem remain, because the new problem would be graded with them. Renaming and importing do so already.
- Out of scope, for phase 3: creating step by step, and not publishing an existing problem that has no tests, languages or statement.

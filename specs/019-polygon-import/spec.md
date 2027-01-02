# Feature Specification: A Faithful Polygon Import

**Feature Branch**: `acsfid/polygon-import`, on top of `acsfid/problem-steps` (spec 018)

**Created**: 2027-01-02

**Status**: Draft; the choices in it were made by the user on 2027-01-02

**Input**: User description (Vietnamese, condensed): "Review the bugs of uploading a Polygon package. When I upload a package that is not divided into subtasks, every single test is made a subtask." Then, on the proposals in [polygon-import-input.md](../polygon-import-input.md): "2C, partial by default; 4A, but testlib.h should already be there on the site; 6: allow decimal points for tests; 12C; the rest A."

A setter who prepared a problem on Polygon expects the same problem here. Today the import changes how it is scored, can accept wrong solutions, breaks some problems altogether, and refuses packages that could be used. The package that started this, `spiderman`, has 50 tests of 2 points and no groups, and arrives as 50 subtasks.

**Terms**

- **Package**: the full zip that Polygon builds for one problem. **Group**: a named set of tests in it.
- **Single test**: a test that is scored on its own, outside any subtask.
- **Subtask**: tests that score together, all or nothing, and may depend on earlier subtasks.
- **Each-test group** and **complete group**: Polygon's two ways to score a group, by every test or all or nothing.
- **Preview**: what the site shows after reading a package and before it creates anything.
- **Note**: a sentence on what the setter still has to look at after an import.

## Clarifications

### Session 2027-01-02

- Q: What does a test without a group become? → A: A single test with its own points. So do the tests of an each-test group, unless dependencies tie it to another group.
- Q: How is a package without points and groups scored? → A: The setter chooses in the preview. Partial scoring is chosen at first.
- Q: Which extra source files come along with a checker or interactor? → A: The header files it needs, except `testlib.h`, for which the site uses its own.
- Q: What happens to decimal points? → A: A test can be worth a decimal number of points. Nothing is multiplied or rounded.
- Q: Who changes how production stores points, so that decimals fit? → A: The release does it automatically.
- Q: What happens to problems imported earlier? → A: Nothing. Whoever wants the new form imports the package again.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Tests keep the form they had on Polygon (Priority: P1)

A setter imports a package with 50 tests of 2 points and no groups. The problem has 50 single tests of 2 points, and no subtask.

**Why this priority**: it is the reported fault, and it concerns most packages with points.

**Independent Test**: Import the real `spiderman` package and packages with every kind of group, look at the test list, and submit a solution that is right on some tests only.

**Acceptance Scenarios**:

1. **Given** tests with points and no groups, **When** the package is imported, **Then** each is a single test with the points and the order of the package.
2. **Given** an each-test group without dependencies on either side, **Then** its tests are single tests.
3. **Given** an each-test group that needs a group or is needed by one, **Then** each of its tests is a subtask of its own that keeps the dependencies, and the preview says why.
4. **Given** complete groups, **Then** each is one subtask with its points and dependencies, as today, also beside single tests.
5. **Given** a solution right on 20 of the 50 tests, **Then** it gets 40 of 100.
6. **Given** tests of 2.5 points, **Then** they are imported, shown and scored as 2.5.

---

### User Story 2 - The verdict is the one Polygon gives (Priority: P1)

A setter imports an interactive problem, one whose checker uses a header file, or one that reads and writes files. Solutions get the verdict they get on Polygon.

**Why this priority**: today a wrong solution can be accepted, and a right one can never be.

**Independent Test**: With a real judge, import one package of each kind and submit a right and a wrong solution to each.

**Acceptance Scenarios**:

1. **Given** an interactor that only records the answer and a checker that judges it, **When** a wrong solution is submitted, **Then** it is not accepted, and a right one is.
2. **Given** an interactor that refuses a solution, **Then** the solution is not accepted, whatever the checker would say.
3. **Given** a checker or interactor that uses header files of the package, **Then** solutions are judged without a system error.
4. **Given** that problem, **When** the setter later changes its limits, tests or checker settings, **Then** it still judges without a system error.
5. **Given** a package that carries its own `testlib.h`, as real ones do, **Then** the site's is used and no note mentions it.
6. **Given** a header that is needed and not in the package, **Then** the import is refused with the name of the file.
7. **Given** a package that reads `sum.inp` and writes `sum.out`, **Then** the problem does so too, its page tells solvers the names, and a solution that uses these files is accepted.

---

### User Story 3 - Packages that can be used are not refused (Priority: P2)

A setter whose package lacks points, names its tests differently or has limits beyond the site's can still import it.

**Why this priority**: there is a way around today, by changing the problem on Polygon and building it again, but it is slow.

**Independent Test**: Import a package of each kind without changing it on Polygon.

**Acceptance Scenarios**:

1. **Given** no points and no groups, **Then** the preview asks how to score, "Chấm từng phần" or "Đúng hết mới có điểm", with the first chosen; all tests are single tests of 1 point either way.
2. **Given** groups and no points anywhere, **Then** every group gets the same points, and a note says so.
3. **Given** a single testset that is not called "tests", **Then** it is used.
4. **Given** a time limit of 120 seconds, **Then** the preview shows it as not allowed and lets the setter change it before creating.

---

### User Story 4 - The setter sees what will be made (Priority: P2)

The preview and the test list are short and right, and pictures of the statement are there.

**Why this priority**: it saves checking and repairing by hand.

**Independent Test**: Import a package with 50 tests and two pictures, on a computer and at 375 px, and compare the counts and the statement with the package.

**Acceptance Scenarios**:

1. **Given** 50 single tests of 2 points, **Then** the preview says so in one line; single tests with different points are summed up as their number and total.
2. **Given** a problem with 20 tests in subtasks, **Then** the Tests part says 20, and numbers the tests from 1 to 20 without counting where subtasks begin and end.
3. **Given** a LaTeX statement with pictures in formats the site shows, **Then** they stand in the description at their places.
4. **Given** a picture that is missing or cannot be shown, **Then** the text keeps its name at that place and a note names it.
5. **Given** a note that tells the setter to change something, **Then** it names the part of the problem where that is done.

---

### User Story 5 - A reviewer knows what to look at (Priority: P3)

A reviewer accepts a suggestion that came with a package and sees the same notes as someone who imports it.

**Why this priority**: today these notes are lost without a word, but suggestions with packages are rarer.

**Independent Test**: Suggest a problem with a package that gives notes, accept it, and compare the notes with those of an import.

**Acceptance Scenarios**:

1. **Given** a suggestion with a package, **When** it is accepted, **Then** the reviewer sees every note of the import in their language.
2. **Given** a package without points and groups in a suggestion, **Then** scoring is partial, and the reviewer can change it in Settings.

### Edge Cases

- Tests worth 0 points beside others with points: left out with a note, as today.
- Groups without points beside tests without a group: those tests together get the same points as one group, as one more subtask, and a note says so.
- An each-test group without points, in a package without any: its share is divided equally among its tests.
- Points finer than three decimals: kept as they are; shown rounded to three.
- A checker that gives points itself: the points of a test stay those of the package, so its numbers still fit.
- Two header files with the same name, or a header in another folder: the one the program would find on Polygon is used; if that is not possible here, the import is refused with the name.
- A header that needs another header: both come along.
- A missing header that is included only under a condition (`#if`), such as one for another system: the import goes on, with a note.
- A package with points and a single test, or a single complete group: that test or subtask keeps its points; it is worth everything, as today.
- A checker that gives points itself in a package without points: a test is worth 1 point here, so a checker that gives more fails; a note says so.
- A checker that is not C++ with testlib beside an interactor: the interactor alone decides, and a note says so.
- Only one of the two file names is set: the other direction stays standard.
- Several testsets and none called "tests": refused, with their names.
- The package changes between preview and creating, the code is taken, or the setter leaves: as today, nothing half-made stays, including pictures.
- A person who may import but may not upload pictures elsewhere: the pictures of their package are still taken over.

## Requirements *(mandatory)*

### Functional Requirements

**Tests and points**

- **FR-001**: Tests without a group MUST become single tests with their own points, in the order of the package.
- **FR-002**: Tests of an each-test group MUST become single tests, except when the group needs another or is needed by one; then each MUST be a subtask that keeps the dependencies, and the preview MUST say why.
- **FR-003**: Complete groups MUST become subtasks with the points and dependencies they have today.
- **FR-004**: A test and a subtask MUST be able to have decimal points, from the import and, where points can be typed today (a subtask added from a zip), by hand, and MUST be scored with exactly these. Points MUST be above 0 and at most 1,000,000.
- **FR-005**: Wherever points of tests are entered, shown, downloaded or used in a score, decimals MUST be kept; existing whole points MUST look and score as before.
- **FR-006**: A package without points and groups MUST become single tests of 1 point. The preview MUST offer partial scoring and all or nothing, with partial chosen.
- **FR-007**: A package with groups and no points MUST give every group the same points, with a note.
- **FR-008**: The only testset of a package MUST be used, whatever its name.

**Judging**

- **FR-009**: When a package has an interactor and a C++ testlib checker, a solution MUST pass both to be accepted.
- **FR-010**: Header files of the package that the checker or interactor needs, directly or through another header, MUST be stored with the problem, in the program that needs them. `testlib.h` MUST NOT be; the site's own is used.
- **FR-011**: Header files MUST survive every later change of the problem, until the setter replaces or removes the program that needs them.
- **FR-012**: A needed header that the package does not hold MUST be named in a refusal, except system headers. One included only under a condition MUST be named in a note instead.
- **FR-013**: File names for input and output MUST be taken from the package and shown to solvers.

**Preview, notes and statement**

- **FR-014**: The preview MUST let the setter change the time and memory limits, under the same rules as a problem written by hand, and MUST mark values that are not allowed before creating.
- **FR-015**: The preview MUST sum up single tests in one line and list subtasks one by one.
- **FR-016**: The Tests part MUST count and number tests only, not the beginnings and ends of subtasks.
- **FR-017**: Pictures of a LaTeX statement that the package holds MUST be copied into the description at their places, under the same limits for size and format as pictures uploaded by hand. Others MUST be named in a note.
- **FR-018**: Accepting a suggestion with a package MUST show the reviewer the same notes as an import.
- **FR-019**: Notes that are no longer true (interactor beside checker, file input and output) MUST go, and the others MUST name the present parts of the problem. All texts MUST exist in Vietnamese and English.

**Safety**

- **FR-020**: The import MUST remain all or nothing, hidden, and limited to those who may import today.
- **FR-021**: Files of a package MUST NOT be able to replace anything outside the new problem, including files of the judge.
- **FR-022**: Problems imported earlier MUST NOT be changed, and MUST keep their scores.
- **FR-023**: The release MUST make the stored points accept decimals by itself, once, without changing any existing value. Starting again, or several servers starting together, MUST be harmless, and a failure MUST be reported and MUST NOT leave the site working with decimals it cannot store.

### Key Entities

- **Package**: tests with points and groups, limits, programs with their headers, statements with pictures, file names.
- **Test**: input, answer, order, points (decimal), and the subtask it belongs to, if any.
- **Subtask**: points (decimal), tests, and the earlier subtasks it needs.
- **Import choice**: scoring and limits that the setter sets in the preview, beside the code, name, points, group and languages of today.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The real `spiderman` package gives 50 single tests of 2 points and no subtask, and its main solution is accepted.
- **SC-002**: For at least ten packages that cover every kind of scoring, a right, a partly right and a wrong solution get the points that the package's rules give, all of them exactly.
- **SC-003**: In packages with an interactor and a checker, no wrong solution is accepted.
- **SC-004**: No package that is imported makes its main solution end in a system error because of a missing file.
- **SC-005**: The packages of this review that were refused for decimal points, missing points, the name of the testset or the limits can all be imported without going back to Polygon.
- **SC-006**: A setter can say from the preview how many tests and subtasks the problem will have without counting, for a package of 50 tests on a phone.
- **SC-007**: Problems that exist before the release have the same test list, points and scores after it.

## Assumptions

- Packages are those that Polygon builds today; the four `spiderman` files of 2026 and 2027 show their form. The standard package without its tests is still refused, with the advice to download the full one.
- The scoring choice is offered only where the package says nothing. It can be changed later in Settings like for any problem.
- Production stores points of tests as whole numbers only, as the local copy does. The release widens that by itself (FR-023); nobody runs anything by hand.
- The site has `testlib.h` on every judge. That holds for the local judge; the plan checks it for production.
- Out of scope: updating an existing problem from a new package, taking over other solutions than the main one, statements that exist only as HTML, percentages given by a checker (`_pc`), a tool for problems imported earlier, and the look of the checker settings and select boxes (spec 020).

# Feature Specification: Making a Problem Step by Step

**Feature Branch**: `acsfid/problem-steps`, on top of `acsfid/problem-form-guidance` (spec 017)

**Created**: 2027-01-02, rewritten the same day after looking at how Polygon works ([research.md](./research.md))

**Status**: Approved by the user on 2027-01-02

**Input**: User description (Vietnamese, condensed): third of three phases from the review of 2027-01-01: "8C, with UX and UI considered carefully and editing kept convenient, and with the guarantee of 8B". On 2027-01-02: "D1 A, with the Polygon import as a choice when pressing create; D2 no, but a field for a sample code and a warning at the top when there is none or it is not accepted; D3 A; D4 A", then "1A, 2A; take Polygon's mechanism as a model; setters must be able to create quickly and still end up with a correct, rigorous problem; the interface must be tidy, easy to read and logical, so that setters know what they are doing; points start at 2, with guidance".

Creating a problem is one long form of about 30 fields, its tests are on another page, trying it on a third, importing on a fourth, and publishing is a checkbox offered before any test can exist. Nothing says what is missing, nothing checks that the tests, the limits and the examples agree, and a solver learns only after sending a solution that it cannot be judged.

Three ideas come from Polygon: a problem has a main solution and others that are expected to fail; all of them are run on all tests and compared with what was expected; and a check before release separates what blocks from what only deserves a look. Its learning curve (ten pages, scripts, packages, revisions) is left behind.

**Terms**

- **Setter**: as in spec 016. **Editor**: anyone who may edit the problem.
- **Parts**: Statement ("Đề bài"), Settings ("Phân loại & giới hạn"), Tests ("Test"), Sample code ("Code mẫu"), Publish ("Kiểm tra & công khai").
- **Own limit**: as in spec 017, the time and memory that a problem gives to one language instead of its general limits.
- **Ready**: has a statement or a PDF, at least one language, and at least one test the judges can use. A problem whose tests are managed by hand ("Quản lý test thủ công") needs only the statement and a language.
- **Locked**: nobody can submit, because the problem has no language, or has no test and its tests are not managed by hand.
- **Sample code**: the one main solution, expected to be accepted ("Code mẫu").
- **Check code**: a further solution with what is expected of it ("Code kiểm chứng"): accepted, wrong answer, or too slow.
- **Run**: judging a sample or check code on all tests.
- **Confirmed**: the sample code was accepted, and neither it, nor the tests, checker or limits changed since.
- **Blocker** ("Phải sửa") and **remark** ("Nên xem lại"): what the check finds. Only blockers prevent publishing.

## Clarifications

### Session 2027-01-02

- Q: Which shape do creating and editing have? → A: One frame with five parts for both. Importing from Polygon is a choice at the start of creating, not a page of its own.
- Q: Must a trial pass before publishing? → A: No. The problem has a field for a sample code, and a warning stands at its top while there is none or it is not accepted.
- Q: What happens when the last test or language of a public problem is taken away? → A: It is allowed after a warning; the problem stays public and submitting is locked.
- Q: What happens to problems that are public without tests today? → A: They stay public with submitting locked, and can be filtered.
- Q: Who sees the warning about the sample code? → A: Only those who may edit the problem.
- Q: Does a Polygon import take over the main solution? → A: Yes, if the problem allows its language.
- Q: What are the points of a new problem? → A: 2, with this guidance: 1-2 introductory and basic; 2-3 advanced, provincial and regional contests; 3-5 national contests, rare or combined topics.
- Q: How are the first three parts divided? → A: Statement holds only what a solver reads; Settings holds how the problem is classified and what it is judged with (group, types, points, limits, languages); Tests holds the test data. Own limits are set in the table of languages in Settings, and their separate page goes.
- Q: Are check codes with an expected result, which the user had not asked for, part of this? → A: Yes, optional.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Nothing unsolvable is published or submitted to (Priority: P1)

A setter who publishes too early is told everything that is missing. A solver who opens a problem that cannot be judged sees that, and why, before writing anything.

**Why this priority**: it protects solvers from every unfinished problem, old or new, and is useful without the rest.

**Independent Test**: Try to publish problems lacking each of the three things, by the page and by a direct request; open a public problem without tests as a solver, also in a contest and an exam.

**Acceptance Scenarios**:

1. **Given** a hidden problem without tests and languages, **When** anyone makes it public in any way, **Then** it is refused, both are named at once, and nothing changes.
2. **Given** a new problem sent with "public" set and no tests, **Then** it is refused, unless its tests are managed by hand and the rest is there.
3. **Given** a locked problem, **When** a solver opens it, in practice, a contest or an exam, **Then** the submit button is inactive and the reason stands beside it; an editor also sees a link to the missing part.
4. **Given** a public problem that is not ready, **When** an editor saves another field, **Then** it is saved and the problem stays public.

---

### User Story 2 - The quick way to a complete problem (Priority: P1)

A setter has a statement, a zip of tests and a solution. They type the name and the statement, drop the zip, paste the solution and publish. Everything else already has a sensible value.

**Why this priority**: this is the request itself: fast, without giving up correctness.

**Independent Test**: With those three things at hand, create and publish a problem by hand and one from a package, on a computer and a phone, touching nothing that is not required. Leave each halfway once and come back.

**Acceptance Scenarios**:

1. **Given** "Tạo bài tập", **Then** it offers "Soạn từ đầu" and "Nhập từ Polygon" with a sentence on each, for those who may import. There is no separate import entry in menus, the problem list or the overview.
2. **Given** "Soạn từ đầu", **When** name and statement are filled in and "Lưu và tiếp tục" is pressed, **Then** the problem is stored hidden and the next part opens.
3. **Given** Settings, **Then** it starts with the usual group, 1 second, 256 MB, 2 points, partial scoring and all languages, and can be passed with one press.
4. **Given** a package, **When** it is read and confirmed, **Then** the hidden problem opens at the first part that needs something, with the notes on the package readable until dismissed.
5. **Given** a stored problem, **When** the setter leaves and opens it later, **Then** it opens at the first part that is missing something, with everything that was saved.
6. **Given** any part of a stored problem, **When** it is pressed in the bar, **Then** it opens, whatever is missing elsewhere.

---

### User Story 3 - Always knowing what one is doing (Priority: P1)

In each part a setter sees what it is for, what has to be filled in, what is optional, and what comes next.

**Why this priority**: the present form hides five important fields among thirty.

**Independent Test**: Ask a person who never made a problem to make one without help, and note where they stop. Compare each part with [screens.md](./screens.md) at 375 and 1440 px.

**Acceptance Scenarios**:

1. **Given** any part, **Then** one sentence says what it is for, required fields come first and are marked, and optional ones are folded under named headings that say what is set.
2. **Given** the bar of parts, **Then** each part says in words whether it is done, missing something, or has remarks; on a phone it shows the present part and opens the list.
3. **Given** anything open, **Then** one strip under the bar says the next thing to do and leads there; there is never more than one strip.
4. **Given** the points field, **Then** the three ranges of the guidance stand beside it; pressing one puts in its middle (1.5, 2.5, 4) and the setter can type any other.
5. **Given** points outside 1 to 5, **Then** it is allowed with a remark. Points of a subtask are always called "điểm subtask", never just "điểm".
6. **Given** a word a newcomer does not know (checker, subtask, time limit of a language), **Then** a short explanation is one press away.

---

### User Story 4 - Editing stays quick (Priority: P1)

A setter opens a finished problem, changes the time limit and a word of the statement, and saves once.

**Why this priority**: problems are edited far more often than created; steps must not get in the way.

**Independent Test**: Change one field in each part of a finished problem and count the presses; repeat with two people at once.

**Acceptance Scenarios**:

1. **Given** unsaved changes in Statement, Settings and Publish, **When** the setter moves between all five parts, **Then** nothing is lost or asked, and one "Lưu" stores them all.
2. **Given** a ready problem, **Then** it opens at Statement, and changing one field takes at most one press more than today.
3. **Given** unsaved changes, **Then** the save bar is in view and says so, and Ctrl+S or Cmd+S saves. Leaving the problem asks first.
4. **Given** errors in two parts, **When** the setter saves, **Then** the error list names the parts, and an entry opens the part at the field.
5. **Given** another person changed a different field meanwhile, **When** the setter saves, **Then** both changes stay.
6. **Given** an old link to the edit, test data, PDF, import or language limits page, **Then** it opens the matching place.
7. **Given** the languages in Settings, **Then** each is one row: allowed or not, its time and its memory, where an empty box shows the general limit in grey; typing there makes an own limit, emptying it takes it back. All of it is saved with the same "Lưu".
8. **Given** the table is folded, **Then** its line says how many languages are allowed and which have own limits.

---

### User Story 5 - A sample code that proves the problem (Priority: P1)

A setter puts in their solution and has it judged on the spot. Until it is accepted, the problem reminds its editors.

**Why this priority**: an accepted solution is the cheapest proof that tests, checker and limits fit together.

**Independent Test**: With a real judge, give a problem no sample, a wrong one, a right one, and then change a test.

**Acceptance Scenarios**:

1. **Given** a problem without a sample code, **Then** its editors see that at its top, in every part and on its public page, with a link to the part.
2. **Given** a sample code, **When** "Lưu và chấm" is pressed, **Then** it is stored and run, and the result, time and memory of each test appear in place.
3. **Given** it is not accepted, **Then** the warning names the result and the first failing test; **Given** it is confirmed, **Then** there is no warning.
4. **Given** a confirmed sample, **When** tests, checker, limits or code change, **Then** the warning says it has to be run again, and one press does that.
5. **Given** a solver, **Then** neither the codes, nor their runs, nor the warning reach them anywhere.
6. **Given** runs, **Then** they change nobody's points, solved problems, streak or statistics, nor those of the problem, and are in no list of submissions.
7. **Given** a package with a main solution in an allowed language, **When** it is imported, **Then** that is the sample code, not yet run; otherwise the notes say why not.
8. **Given** no tests or languages, or no judge, **Then** the code is saved and the part says what it is waiting for.

---

### User Story 6 - Check codes and the check before publishing (Priority: P2)

A setter adds a slow and a wrong solution. The check runs everything and shows one table: what was expected, what came out. It also looks over the tests and the examples.

**Why this priority**: an accepted sample does not show weak tests or a loose time limit. It is optional, for setters who want to be thorough.

**Independent Test**: With a real judge, a problem whose time limit lets a slow solution pass, whose tests let a wrong one pass, and whose tests have each of the faults in FR-022.

**Acceptance Scenarios**:

1. **Given** a check code expected to be wrong, **When** it is accepted, **Then** a remark says that the tests do not catch it. **Given** one expected to be too slow that is accepted, **Then** a remark says that the limit or the tests let it pass.
2. **Given** several codes, **When** "Chạy tất cả" is pressed, **Then** a table shows per code the expected and actual result, the slowest test, its time and the most memory; opening a row shows each test. On a phone each code is a card.
3. **Given** a confirmed sample that needs more than half the time limit, **Then** a remark proposes three times its slowest time, and one press fills it in, unsaved: as the own limit if its language has one, else as the general limit.
4. **Given** examples in the statement that are not among the tests, **When** "Thêm ví dụ vào test" is pressed, **Then** they are added in front, so that the sample code is run on them too. With subtasks, the setter chooses which one they belong to.
5. **Given** the check has run, **Then** blockers come first, then remarks, each with the place to fix it, and a line says what was checked without finding anything.
6. **Given** a remark the setter knows about, **Then** it never prevents publishing.

---

### User Story 7 - Publishing in one place (Priority: P2)

A setter opens the last part and sees what is ready, what deserves a look, and who will see the problem.

**Why this priority**: the rule of story 1 already protects; this makes it understandable.

**Independent Test**: Open the part as site staff, an organization administrator and a suggester, with a ready and an unfinished problem.

**Acceptance Scenarios**:

1. **Given** a blocker, **Then** the publish button is inactive and each blocker leads to its part.
2. **Given** a ready problem, **Then** it says who will see it, everyone or the members of which organizations. Without a confirmed sample, pressing asks once.
3. **Given** a public problem, **Then** the same place hides it, always.
4. **Given** someone without the right to publish, **Then** they see the same list and who decides instead of the button.
5. **Given** unsaved changes, **When** publish is pressed, **Then** they are saved first; if that fails, nothing is published.

---

### User Story 8 - Finding and keeping old problems in order (Priority: P3)

An administrator lists public problems without tests. A setter who empties a public problem is warned.

**Why this priority**: it cleans up what exists; solvers are already protected.

**Independent Test**: Filter the admin list for each thing missing; delete the last test and the last language of a public problem.

**Acceptance Scenarios**:

1. **Given** the admin list, **Then** a problem shows "Thiếu đề", "Thiếu ngôn ngữ" or "Thiếu test", and the list can be filtered by each and by "Chưa có code mẫu đạt".
2. **Given** a public problem with one test or one language, **When** it is taken away, **Then** a warning says that submitting will be locked; on confirmation it is done and the problem stays public. Replacing all tests in one upload does not warn.
3. **Given** a contest with a locked problem, **Then** its edit page says so to its organizers.

### Edge Cases

- Tests that only the judges know, from the old site, count as tests. If it cannot be told whether there are tests, the problem is neither locked nor kept from being published.
- Tests that were not handed over to the judges count as missing until they are.
- A test is deleted between opening the last part and publishing: refused, and the list is updated.
- A page that was open while the problem became locked: the server refuses as today, the code stays, and the page shows the lock.
- Bringing back a dissolved organization restores its problems as they were, without this check.
- A copied problem takes sample and check codes along, not run. Deleting a problem deletes them.
- The language of a code is no longer allowed: the code is kept and the warning says so.
- A problem whose languages all take files has no sample code and no warning about it.
- Runs wait behind contest submissions, and a second run of the same code replaces one that is still waiting.
- Two editors save the same code: the later one is told that it changed meanwhile and decides.
- A statement in PDF or as free text has no examples to compare; the check says that it skipped them.
- A language with an own limit is no longer allowed: its limit is kept, shown in grey, and applies again when the language is allowed again.
- An own limit for time only takes the general memory at the moment of saving, since both are stored; the table then shows both as own.
- A change of an own limit makes only the runs in that language outdated.
- A check code that is "wrong" on some tests and too slow on others satisfies either expectation.
- Problems from before keep their points, whatever they are. A problem that is already public gets no remark about them.

## Requirements *(mandatory)*

### Functional Requirements

**Ready and locked**

- **FR-001**: One rule MUST decide what a problem is missing, used for publishing, for submitting and for every display.
- **FR-002**: The server MUST refuse to make a hidden problem public while it is not ready, in every way this can be done, naming all that is missing. Restoring a dissolved organization is excepted.
- **FR-003**: Saving a problem that is already public MUST NOT be refused because it is not ready.
- **FR-004**: The page of a locked problem MUST have an inactive submit button with the reason, in practice, contests and exams; editors MUST get a link to the missing part.
- **FR-005**: No problem is hidden, published or otherwise changed by introducing this feature.

**The frame**

- **FR-006**: Creating and editing MUST use the same five parts, for site staff, organization administrators and suggesters, each with the fields they have today, placed as in [screens.md](./screens.md).
- **FR-007**: Each part MUST show its purpose and its state in words, and be reachable at any time once the problem is stored.
- **FR-008**: Creating MUST start with the choice between writing and importing for those who may import. The separate import entries MUST go.
- **FR-009**: The first save MUST store the problem hidden. An unfinished problem MUST open at the first part missing something, a ready one at Statement.
- **FR-010**: Only name, code, statement (or PDF), tests and at least one language MUST be needed; the code is suggested from the name and everything else has a starting value.
- **FR-011**: Statement, Settings and Publish MUST share one unsaved state and one save that sends only changed fields. Tests are stored at once, as today.
- **FR-012**: Errors MUST lead to their part and field. Leaving with unsaved changes MUST be confirmed.
- **FR-013**: Addresses in use today MUST keep leading to the matching place.
- **FR-014**: Points MUST start at 2 wherever a problem is created, including suggesting and importing, with the guidance beside the field. Existing problems keep theirs.
- **FR-029**: Own limits MUST be set beside the general limits of the problem, in one table with the allowed languages, and saved together with the rest: all or nothing. Their separate page and menu entry MUST go; the admin list MUST be able to filter problems that have own limits.
- **FR-030**: Own limits MUST follow the rules of spec 016 for time and memory. Only those who may set them today see the boxes; existing ones stay as they are.

**Sample and check codes**

- **FR-015**: A problem MUST be able to hold one sample code and up to five check codes, each with a language, a name, and for check codes what is expected; each at most as long as a submission may be.
- **FR-016**: A run MUST use the same judges, tests, checker and limits as a submission, and show every test's result in place.
- **FR-017**: Runs MUST NOT count as submissions anywhere: not in points, solved marks, streaks, achievements, statistics, lists, limits of waiting submissions or plagiarism checks.
- **FR-018**: Editors MUST see a warning at the top of the problem while the sample code is missing, not accepted, running, outdated or in a language no longer allowed, each in its own words. It gives way to nothing but a blocker.
- **FR-019**: The codes, their runs and the warning MUST NOT reach anyone who may not edit the problem, in any response.
- **FR-020**: A change of tests, checker, limits, language or code MUST make the runs concerned outdated.
- **FR-021**: Importing a package MUST take over its main solution as the sample code when its language is allowed, and otherwise say that it did not.

**The check**

- **FR-022**: The check MUST find, as blockers, what FR-001 calls missing, and as remarks: no confirmed sample; a check code with another result than expected; a sample using more than half the time limit; examples that are not among the tests; two tests with the same input in the same subtask, or both outside any; an empty input or output; points outside 1 to 5 of a hidden problem.
- **FR-023**: Examples of the statement MUST be addable to the tests in one press.
- **FR-024**: Remarks MUST NOT prevent publishing. Publishing without a confirmed sample MUST ask once.

**Publishing and lists**

- **FR-025**: Publishing and hiding MUST be buttons in the last part, with the findings and who will see the problem.
- **FR-026**: The admin list MUST show and filter what is missing. Taking the last test or language from a public problem MUST ask first. Contest organizers MUST see which problems of their contest are locked.
- **FR-027**: Who may create, edit, import and publish MUST stay the same.
- **FR-028**: Everything MUST be usable on a phone, by keyboard and by screen reader, in Vietnamese and English.

### Key Entities

- **Problem**: unchanged, apart from what is worked out about it: missing things, locked, findings.
- **Solution code**: belongs to one problem; main or check, name, language, source, expected result, who saved it and when.
- **Run**: belongs to one solution code; result, time and memory overall and per test, and which state of tests and limits it applies to. Only the last one is kept.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After release, no problem becomes public without a statement, a language or tests, except those with tests managed by hand.
- **SC-002**: With statement, test archive and solution at hand, a setter fills in four things (name, statement, archive, solution) from "Tạo bài tập" to a public problem with a confirmed sample, without leaving the frame.
- **SC-003**: On a locked problem, no submission can be sent from the page, and the reason is visible without pressing anything.
- **SC-004**: Changing one field of an existing problem takes at most one press more than before.
- **SC-005**: Of ten problems with one planted fault each (wrong answer file, too tight or too loose limit, wrong example, doubled test, and so on), the check names the fault in at least nine.
- **SC-006**: All problems that exist before the release have the same visibility, points and statistics after it, and after any number of runs.
- **SC-007**: Opening a problem page is not slower than before, and the admin list stays within a tenth of its present time.
- **SC-008**: No part shows more than seven fields before something is unfolded.

## Assumptions

- Time, memory and languages (all of them) start as today.
- The guidance ranges meet at 2 and 3, as the user gave them; the setter decides.
- The sample code stays the only code in view until a check code is added.
- A code is never run again by itself; an editor presses for it.
- The form for suggesting a problem stays; the draft made from it uses the five parts.
- Out of scope, though Polygon has them: answers produced by the main solution, validators, generators and test scripts, stress tests, revisions. The first two need the judges to return whole outputs or run other programs, which they do not do today; they could be a later phase on top of this one.
- Depends on specs 016 and 017, whose pull requests are still open.

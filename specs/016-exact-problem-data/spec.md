# Feature Specification: Problem Numbers and Tests Are Kept Exactly

**Feature Branch**: none; the work is done on `main`

**Created**: 2027-01-01

**Status**: Implemented

**Input**: User description (Vietnamese, condensed): "Review everything about problems, both the logic and the user flow. For example, a time limit of 0.25 seconds cannot be set." From the review of 2027-01-01 the user chose, for the first of three phases: "1B, 2A, 3C, 4A but time down to the millisecond, 5C also down to the millisecond".

Setters must be able to trust that a problem is what its page says. The review found that it often is not: renaming a problem of 0 points and 64000 KB made it 100 points and 64512 KB; a problem showing no tests was still graded with deleted ones; a broken subtask was reported as uploaded; a time limit of -1 second was stored and failed every solution; and 0.25 seconds was refused by the form although the judges handle it.

**Terms**

- **Setter**: anyone who may edit the problem: site staff, its authors and curators, administrators of its organization, and the suggester of a draft.
- **Judges' tests**: the copy of the tests that submissions are graded with. It is made from the tests on the test data page after every change.
- **Out of step**: the judges' tests are not those of the test data page, because the last change could not be passed on.
- **Subtask**: tests that score together, shown between a start and an end line. A subtask may need earlier ones to be solved.
- **Managed by hand**: a problem whose judge files staff maintain outside the site.

## Clarifications

### Session 2027-01-01

- Q: How are values protected on saving: shown more exactly, or also sent only when changed? → A: Both; only the fields the setter changed are saved.
- Q: What happens when the last test is deleted? → A: The judges lose it too, and a problem without tests accepts no submissions.
- Q: A broken subtask: show the error, or prevent it? → A: Both.
- Q: Which limits may be set? → A: Time from 0.001 to 60 seconds, to the millisecond; at least 1 MB of memory; 0 or more points. They are checked on every way to create or edit.
- Q: How is the time limit entered? → A: Any value down to the millisecond, with quick choices of 0.25, 0.5, 1 and 2 seconds.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Saving changes only what was changed (Priority: P1)

A setter opens a problem, corrects its name and saves. Nothing else about the problem changes.

**Why this priority**: today a harmless correction silently changes the points and limits of a live problem, and nobody is told.

**Independent Test**: Store a problem with 0 points, 0.25 seconds and 64000 KB, rename it in the form, and compare every field before and after.

**Acceptance Scenarios**:

1. **Given** a problem with 0 points, 0.25 s and 64000 KB, **When** the setter opens it, **Then** the form shows 0, 0.25 and 62.5; **When** they change only the name and save, **Then** only the name has changed.
2. **Given** two setters have the same problem open, **When** one saves new points and then the other saves a new name, **Then** both changes are kept.
3. **Given** a setter saved a new name, **When** they change it back on the same page and save, **Then** the first name is stored again.
4. **Given** a filled-in date, licence or suggester, **When** the setter empties it and saves, **Then** it is empty afterwards.
5. **Given** a save that fails, **When** the setter tries again, **Then** what they typed is still there and all of it is sent.

---

### User Story 2 - The judges grade with the tests the page shows (Priority: P1)

A setter who deletes or changes tests can rely on submissions being graded with what the page shows, or is told plainly that they are not.

**Why this priority**: grading with other tests than those shown gives students wrong results.

**Independent Test**: With a real judge, delete tests one by one down to none, submitting after each step, and make passing them on fail once.

**Acceptance Scenarios**:

1. **Given** a problem with one test, **When** it is deleted, **Then** the judges no longer have it, and a submission is refused with "this problem has no tests yet" instead of being graded or ending as an internal error.
2. **Given** that problem, **When** a test is added, **Then** submissions are accepted and graded with the new test only.
3. **Given** a subtask with two tests, **When** its start line is deleted, **Then** after a question naming the number of tests, the whole subtask is gone.
4. **Given** a subtask with one test, **When** that test is deleted, **Then** the setter is told that the whole subtask goes, and it does.
5. **Given** three subtasks of which the third needs the first two, **When** the first is deleted, **Then** the remaining last one needs exactly the subtask that used to be second.
6. **Given** a change that cannot be passed on, **When** it is saved, **Then** no message of success appears, and the test data page says that submissions are still graded with the old tests, why, and offers to try again.
7. **Given** that notice, **When** the page is opened again, by this or another setter, **Then** it is still there; **When** trying again works, or a later change is passed on, **Then** it is gone.
8. **Given** a list of tests that was already broken before this release, **When** the page is opened, **Then** the notice shows, and a left-over start or end line can be deleted.

---

### User Story 3 - Limits that make sense (Priority: P1)

A setter sets a limit to the millisecond, and a value that cannot work is refused with an explanation.

**Why this priority**: it is the problem the user reported, and values that cannot work fail every solution.

**Independent Test**: In the form, enter 0.25, 0.125 and each quick choice, then values just outside each limit; repeat through every other way to create or edit a problem.

**Acceptance Scenarios**:

1. **Given** the form, **When** the setter enters 0.25 or 0.125 seconds, **Then** it is saved exactly, and a solution running clearly longer fails on time.
2. **Given** the form, **When** the setter presses "0.5 giây", **Then** the field shows 0.5 and the choice is marked.
3. **Given** a time of 0, -1, 60.5 or 0.0005 seconds, memory under 1 MB, or negative points, **When** the setter saves, **Then** nothing is sent, and the reason stands next to each wrong field.
4. **Given** the same values sent in any other way, **Then** the server refuses them and stores nothing.
5. **Given** a problem with 90 seconds from before this rule, **When** its name is changed, **Then** it is saved; **When** the time is changed to 80, **Then** it is refused.
6. **Given** a new problem worth 0 points, **When** it is created, **Then** it is stored with 0 points.

### Edge Cases

- **Nothing was changed**: saving succeeds and changes nothing.
- **Two setters change the same field**: the last one counts, as today. A list of people, types or languages is one field.
- **Managed by hand**: its judge files are never emptied by the site, and submissions are never refused for missing tests.
- **The server cannot tell whether the judges have tests**, for example because their folder is not connected: the submission is accepted, as today.
- **Problems from the old site**, whose tests exist only as judge files: submissions are accepted as today.
- **Deleting the last test cannot be passed on**: the notice shows, and trying again takes the tests away.
- **A file used by two tests**: it stays while one of them remains.
- **Submissions already waiting when the last test is deleted**: they end as they would today.
- **Contest and exam problems without tests**: refused in the same way, without using up an attempt.
- **Copy of a problem**: it takes the stored values as they are, also old ones.
- **Import of a package with limits out of range**: refused with the reason; nothing is left behind. An import still asks for more than 0 points, as today. Accepting a suggestion with such a package uses the default limits and says so, because the reviewer cannot change the package.
- **Limits of organization administrators and suggesters** (10 seconds, 1 GB): unchanged, in addition to these.

## Requirements *(mandatory)*

### Functional Requirements

**Saving a problem**

- **FR-001**: Saving the form of an existing problem MUST change only fields whose value differs from the one the form was opened with or last saved.
- **FR-002**: The form MUST show points, time and memory exactly as stored, including 0 and fractions of a MB. This MUST also hold for the limits of single languages.
- **FR-003**: Emptied dates, licences and suggesters MUST be stored as empty.

**Limits**

- **FR-004**: The server MUST accept a time limit only from 0.001 to 60 seconds in whole milliseconds, a memory limit only from 1 MB, and points only from 0, whenever they are set or changed: creating, editing, suggesting, importing (suggested packages: see Edge Cases), for an organization, and for a single language. Anything else MUST be refused with the reason, storing nothing.
- **FR-005**: A stored value outside these limits MUST stay usable and MUST NOT block other changes until it is itself changed.
- **FR-006**: The form MUST check the same limits before sending and MUST show the reason at each wrong field, readable by screen readers.
- **FR-007**: The time limit field MUST take milliseconds and offer 0.25, 0.5, 1 and 2 seconds as one-press choices. The chosen one MUST be marked.

**Tests**

- **FR-008**: When the last test of a problem is deleted, the judges MUST no longer have any test of it. Checker and grader settings MUST stay.
- **FR-009**: A submission to a problem whose judges have no test MUST be refused with an explanation, MUST NOT be stored, and MUST NOT use up an attempt.
- **FR-010**: FR-008 and FR-009 MUST NOT apply to problems managed by hand.
- **FR-011**: Deleting the start line, the end line or the only test of a subtask MUST delete the whole subtask. The setter MUST be told so, with the number of tests, before. An end line without a subtask MUST be deletable by itself.
- **FR-012**: After a subtask is deleted, each later subtask MUST need the same remaining subtasks as before.
- **FR-013**: While a problem is out of step, its test data page MUST say so with the reason, to every setter and after reloading. A change that was not passed on MUST NOT be reported as a plain success.
- **FR-014**: The notice MUST offer to pass the tests on again, also when no test is left, and MUST disappear when that works.

**General**

- **FR-015**: All texts MUST be in Vietnamese and English. The form and the notice MUST work at 375 px width, in light and dark, and by keyboard.
- **FR-016**: Each of FR-001 to FR-014 MUST be covered by an automated test. FR-008 and FR-009 MUST also be tried with a real judge.

### Key Entities

- **Problem**: points, time limit, memory limit, and whether it is managed by hand.
- **Limit of a language**: time and memory of one problem for one language.
- **Test**: one line of the test data page: a single test, or the start or end of a subtask, with order, points and needed subtasks.
- **State of the judges' tests**: in step, or out of step with a reason.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For every field of a problem, changing only that field leaves all others exactly as they were.
- **SC-002**: In every state reached by adding, changing and deleting tests, a submission is graded with the tests shown, is refused because there are none, or the page says the judges are out of step.
- **SC-003**: No way to create or edit a problem stores a value outside the limits.
- **SC-004**: A setter sets a time limit of 0.25 seconds with one press.
- **SC-005**: No submission ends as an internal error because its problem has no tests, apart from problems managed by hand.

## Assumptions

- 60 seconds is the longest time limit a new or changed problem needs. Problems above it keep theirs (FR-005).
- Values finer than a millisecond are refused, not rounded, so that no number changes silently.
- "At least 1 MB" has no new upper limit for staff; the existing ones for organizations and suggesters stay.
- Out of scope, for later phases: rules for new problem codes, a list of errors on top of the form, showing solvers the limit of their language, empty test files, drag and drop, reordering tests, creating with only a PDF, and creating step by step, including not publishing without tests.

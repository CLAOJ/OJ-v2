# Feature Specification: Timed Mock Exams

**Feature Branch**: none created by this spec

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "Timed mock exams (phase 2 of the exam library): a signed-in student sits a published exam from the library against the clock, in practice mode (results shown straight away) or exam mode (results hidden until the end, everywhere: submission pages, lists, live updates, solved marks, profile points). Afterwards: score per problem, time spent, past attempts, and medal cutoffs where known. The learning loop (track links, suggested lessons, user contributions, class assignments) is phase 3 and out of scope."

The exam library (`specs/005-exam-library`) lets students find an exam and solve its problems at leisure. This feature lets them sit it: start a clock, work on the problems as in the exam room, then see how they did.

Words used below:

- **Attempt**: one sitting of one exam by one student, from start to end. For an exam of several days, one sitting of one of its days.
- **Practice mode**: a timed attempt in which each result shows as soon as it is judged.
- **Exam mode**: a timed attempt in which results stay hidden until the attempt ends.
- **Result**: anything that tells how a submission did: verdict, points, test cases, time and memory used, judge feedback, or a mark, count or total that changes because of it. A compile error is not a result (FR-013).
- **Editor** and **publisher**: as in the exam library.

## Clarifications

### Session 2026-12-29

- Q: Does an attempt at an exam of several days cover one day or the whole exam? → A: One day. The duration is per day, and the exam page adds up the best score of each day to compare with the cutoffs.
- Q: Which submission gives a problem's score? → A: The last one in exam mode, the best one in practice mode.
- Q: Do the page limits of exam mode apply only to the website, or does the server also refuse other requests? → A: Only to the website. The server keeps hiding what FR-010 to FR-012 name.
- Q: Do staff have the same page limits when they sit an exam in exam mode? → A: Yes, exactly the same as students, including the admin pages and logging out.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Sit an exam against the clock (Priority: P1)

A student opens an exam, reads how long it takes and what the rules are, chooses practice mode and starts. The remaining time stays in sight while they read problems and submit. When time runs out, or when they choose to finish, they see their score per problem.

**Why this priority**: The clock and the final score are the core of a mock exam, and are useful even without hidden results.

**Independent Test**: Start an exam in practice mode, submit to two problems, finish, and compare the result page with the submissions.

**Acceptance Scenarios**:

1. **Given** a published exam with a known duration, **When** a signed-in student chooses to sit it, **Then** they see the duration, the number of problems, the rules of each mode, and that the clock cannot be paused, before anything starts.
2. **Given** a running attempt, **When** the student opens the exam or any of its problems on any device, **Then** they see the remaining time, and it agrees between devices.
3. **Given** a running attempt, **When** the student closes the browser and returns before the end, **Then** the attempt is still running and the clock did not stop.
4. **Given** a running attempt, **When** time runs out, **Then** it ends by itself, and later submissions do not count in it.
5. **Given** a running attempt, **When** the student chooses to finish early and confirms, **Then** the attempt ends and the result page opens.
6. **Given** an exam without a known duration, **When** a student wants to sit it, **Then** they choose a duration themselves, and the result page says it was their own choice.
7. **Given** a guest, **When** they open an exam, **Then** they are invited to sign in to sit it.
8. **Given** an exam of two days, **When** a student chooses to sit it, **Then** they pick a day, and the attempt has only that day's problems and lasts one day's duration.

---

### User Story 2 - Sit an exam with results hidden (Priority: P1)

A student preparing for HSG wants the pressure of the real exam. They choose exam mode. Each submission is confirmed as received, and nothing on CLAOJ tells how it did until the attempt ends. Then all results appear together.

**Why this priority**: This is what sets a mock exam apart from the virtual contests CLAOJ already has. A single leak makes the mode worthless.

**Independent Test**: In exam mode, submit one correct and one wrong solution, then check every place in FR-012 as the student, as another student and as a guest. Nothing may differ between the two submissions. Finish and check that all results appear.

**Acceptance Scenarios**:

1. **Given** a running exam mode attempt, **When** the student submits, **Then** they see that the submission was received and when, and not its result.
2. **Given** the same attempt, **When** the student looks at their submissions, the problem list, the exam page, their profile or a live update, **Then** none of them shows or implies a result.
3. **Given** the same attempt, **When** someone else looks at the student's submissions or profile, **Then** they see no result either.
4. **Given** the same attempt, **When** a submission does not compile, **Then** the student sees the compile error.
5. **Given** the attempt ends, **When** the student opens any of those places, **Then** results, solved marks and points are as they would have been without the attempt.
6. **Given** an exam mode attempt in which a problem's first submission was better than its last, **When** the attempt ends, **Then** the last one gives the score, and the start screen had said so.
7. **Given** a running exam mode attempt, **When** the student opens another page, such as the problem list, a contest or another problem, **Then** they are led back to the exam, and logging out is not offered until they finish.
8. **Given** time runs out while submissions are still being judged, **When** the student opens the result page, **Then** it says which problems are still being judged and completes itself.

---

### User Story 3 - Look back at results and past attempts (Priority: P2)

After an attempt the student sees the score and time for each problem and the total. Later they sit the exam again and compare the two attempts.

**Why this priority**: The review is where the student learns, but it needs attempts first.

**Independent Test**: Finish two attempts at one exam and check both result pages and the list of attempts.

**Acceptance Scenarios**:

1. **Given** a finished attempt, **When** the student opens its result page, **Then** they see, for each problem, the score out of its maximum, the number of submissions and the time of the submission that counted, along with the total and the time spent.
2. **Given** several finished attempts, **When** the student opens the exam, **Then** they see all of them with date, mode, total and time spent, newest first, and which one is their best.
3. **Given** a finished attempt, **When** another student or a guest tries to open it, **Then** it is not found.
4. **Given** a finished attempt, **When** the student opens the result page, **Then** each problem links to the problem, to the submission that counted and to its editorial if there is one.
5. **Given** a student who had already solved some of the problems before starting, **When** they see the result, **Then** those problems are marked as solved before.
6. **Given** other finished attempts at the same exam and day, **When** the student opens the result page, **Then** they see what percentage of those attempts their score beats.

---

### User Story 4 - Compare the score with the real cutoffs (Priority: P3)

A publisher enters the scores that earned each prize in the real exam. After an attempt, the student sees which prize their score would have reached.

**Why this priority**: Motivating, but few exams have published cutoffs, and the rest works without them.

**Independent Test**: Enter cutoffs for an exam, finish an attempt just below and one exactly at a cutoff, and check what each says.

**Acceptance Scenarios**:

1. **Given** an exam with cutoffs, **When** a student finishes an attempt at an exam without days, **Then** they see the cutoffs and the highest one their score reached, or how much was missing for the lowest.
2. **Given** an exam with cutoffs, **When** a visitor opens the exam page, **Then** the cutoffs stay hidden until they ask for them.
3. **Given** an exam of which CLAOJ has only some problems, **When** a student finishes an attempt, **Then** the cutoffs are shown for information, without saying that any was reached.
4. **Given** an exam of two days with cutoffs, **When** a student has finished both days, **Then** the exam page adds up the best score of each day and compares that total with the cutoffs. After only one day, it says which day is missing.
5. **Given** an exam without cutoffs, **When** a student finishes, **Then** nothing about prizes appears.

### Edge Cases

- **Two devices**: starting twice at once gives one attempt, not two.
- **Another attempt is running**: a student cannot start a second one, for any exam. They are pointed to the running one.
- **Contests**: a student who is in a contest cannot start an attempt, and a student in an attempt cannot join a contest until it ends. Registering ahead for a contest stays possible. If that contest starts during the attempt, the student is not entered but gets the reminder, and can join once the attempt has ended.
- **A submission in the last second**: it counts if the server received it before the end, however long judging takes.
- **A problem shared with another exam or a lesson**: submissions to it from any page during the attempt count in the attempt and are hidden in exam mode.
- **Submissions to problems outside the exam** during an attempt: allowed, not counted, not hidden. In exam mode the website does not lead to those problems, but other tools may still submit to them.
- **Submissions made before the attempt, still being judged at the start**: they do not count and are not hidden.
- **The exam changes during an attempt** (a problem added, removed or reordered, or its maximum score changed): the attempt keeps the problems, maximum scores and duration it started with.
- **The exam is unpublished or deleted, or a problem becomes private**: the running attempt can be finished. Where FR-033 and FR-035 lead to the exam, they lead to the attempt's own page instead. The student keeps their past attempts; a problem they may no longer see appears without its name or link.
- **A rejudge** changes a score: the result page shows the new score. During exam mode it stays hidden.
- **The judge is down or slow**: the clock does not stop. The rules shown before the start say so, and the result page completes itself later.
- **The device's clock is wrong**: the remaining time follows the server.
- **The connection drops**: the remaining time keeps counting down, and what was typed is not lost.
- **Another day of the same exam** during an attempt: its problems count as problems outside the attempt.
- **The days of an exam change** after an attempt: the attempt keeps its own problems and score. It stays in the list, and counts in the total of the days only if its day still has the same problems.
- **Nothing submitted**: the attempt ends with a score of 0 and is listed like any other.
- **A student leaves exam mode by finishing at once**: results appear and that attempt is over; the time spent shows how short it was.
- **Changing mode during an attempt** is not possible.
- **An account is banned or restricted from submitting** during an attempt: the usual rules apply and the clock keeps running.

## Requirements *(mandatory)*

### Functional Requirements

**Starting and running an attempt**

- **FR-001**: Signed-in students MUST be able to start an attempt at any published exam that has at least one problem they may see, in practice mode or exam mode. Guests MUST be invited to sign in.
- **FR-002**: Before the start, the system MUST show the duration, the number of problems CLAOJ has out of the original number where known, the difference between the modes, how the score is made up, and that the clock cannot be paused.
- **FR-003**: The attempt MUST last as long as the exam's duration. If the exam has none, the student MUST choose between 15 minutes and 5 hours, with 150 minutes filled in.
- **FR-004**: For an exam of several days, an attempt MUST cover one day, chosen by the student, in any order. The exam's duration MUST mean the duration of one day, and the editor MUST say so next to the field.
- **FR-005**: A student MUST have at most one running attempt. The rule that keeps contests and attempts apart MUST work in both directions.
- **FR-006**: The remaining time MUST be decided by the server and shown on the exam page and on the pages of its problems, including while submitting. It MUST be announced to screen readers at 15 minutes, 5 minutes and 1 minute before the end, and not every second.
- **FR-007**: An attempt MUST end at its time limit, whether or not the student has a page open, or earlier when the student finishes and confirms. An ended attempt MUST NOT be reopened.
- **FR-008**: Every submission by the student to a problem of the attempt, received between its start and its end, MUST count in it, from whichever page or tool it was sent.
- **FR-009**: Submitting MUST work as it does outside an attempt: same languages, limits and checks.
- **FR-010**: During an attempt in either mode, the student MUST NOT see editorials, comments, topics, or other people's submissions for its problems, nor which other exams they belong to. All of these MUST return when the attempt ends.
- **FR-033**: During an exam mode attempt, the website MUST let the student open only their account settings, the page of the exam, the statements of the attempt's problems, and their own submissions in the attempt. Any other page MUST lead back to the exam. This is a limit of the website only: the server MUST NOT refuse other requests because of it. It applies to staff as to everyone else, the admin pages included.
- **FR-034**: During an exam mode attempt, the website MUST NOT let the student log out, and MUST say that finishing the exam makes it possible again.
- **FR-035**: During an attempt in either mode, opening the list of exams MUST lead to the exam of the attempt, and the exams tab of the navigation MUST be marked, on phones too.
- **FR-038**: Opening a problem MUST NOT put code the student submitted before in the editor, during an attempt or not. Only "Resubmit" on a submission brings it back. Code that was typed and not submitted MUST still be there on the next visit; submitting it MUST remove it from the browser. During an attempt, the editor MUST start empty (with the usual template) for each of its problems whatever was typed before the start, and keep what is typed from then on.

**Hiding results in exam mode**

- **FR-011**: While an exam mode attempt runs, no result of its submissions MUST be visible or possible to work out, for the student or for anyone else, staff included.
- **FR-012**: FR-011 MUST hold everywhere, including:
  - the submission page, its source and test case views, comparisons of submissions, and live updates;
  - submission lists, their filters, sorting and counts (filtering by "accepted" must not reveal which ones were);
  - solved and attempted marks on problems, exams, lessons, tracks and contests;
  - the student's profile: points, solved count, statistics, charts, streak, achievements and rankings;
  - problem statistics, such as the acceptance rate and the number of people who solved it;
  - notifications, e-mails, data exports, and access with an API token;
  - rights that come with solving a problem, such as reading other people's solutions.
- **FR-013**: A compile error MUST be shown, as contestants can compile in the real exam. The system MUST also show that a submission was received, when, for which problem and in which language.
- **FR-014**: Staff who may see all submissions, and people who may edit the problem, MUST still see such a submission and its source code, and that its result is held back until the attempt ends.
- **FR-015**: When the attempt ends, every result MUST appear within one minute, and marks, points, streaks, achievements and statistics MUST be exactly what they would have been without the hiding, dated by when the submission was made.
- **FR-016**: Problem statistics MUST NOT let anyone infer a result while it is hidden. Counting hidden submissions only after the attempt ends is enough.

**Results**

- **FR-017**: After the end, the student MUST see for each problem the score out of its maximum, the number of submissions, and the time from the start to the submission that counted; and for the attempt the total, the maximum total, the time spent and the mode.
- **FR-018**: A problem's score MUST come from the last submission in exam mode, and from the best one in practice mode (the earliest of equally good ones). Submissions that did not compile are left out (FR-019).
- **FR-019**: A submission that did not compile, was cancelled or could not be judged because of a fault in CLAOJ MUST NOT count towards the score. A partly correct submission MUST earn partial points where the problem gives them.
- **FR-020**: Each problem's maximum score MUST be the one the editor entered for the exam, or 100 when none was entered. The problem's own points on CLAOJ MUST NOT be used for the score. During an attempt the exam page MUST always show each problem's maximum score, without the choice to show points and without the problem's own points.
- **FR-021**: Problems solved before the start of the attempt MUST be marked on the result page.
- **FR-022**: The exam page MUST list the student's own ended attempts, newest first, with date, mode, total and time spent, and mark the best one. For an exam of several days the list MUST be per day, with the total of the best score of each day. The student MUST also find all their attempts across exams in one place.
- **FR-023**: Attempts and their scores MUST be visible only to the student and to staff who may see all submissions. To anyone else they MUST appear not to exist.
- **FR-036**: The result page MUST say what percentage of the other attempts at the same exam and day had a lower score, and how many attempts that is, without telling whose they are. Attempts of both modes count, the student's own earlier ones too; attempts that submitted nothing or still wait for a result do not. Nothing is said when there is no other attempt, or when the percentage is below 20.
- **FR-024**: Students MUST be able to sit an exam as often as they like. An attempt cannot be deleted by the student.
- **FR-025**: Attempts MUST NOT add points or ratings of their own. Their submissions count as ordinary submissions, as in FR-015.
- **FR-037**: Two achievements with levels MUST count the different exams a student has finished with at least some points: one in either mode, one in exam mode alone. Sitting the same exam again, or another day of it, adds nothing. An attempt MUST have lasted at least 30 minutes to count; finishing sooner MUST warn about that before the student confirms, and so MUST the choice of a time limit. An achievement MUST NOT appear before the results of the attempt may be seen, and MUST appear within a few minutes of the student finishing, or within two hours when time ran out.

**Exam details for mock exams**

- **FR-026**: Editors MUST be able to enter each problem's maximum score, and cutoffs, each with a name (such as "Giải Nhất") and a lowest score. Both are optional. Changing them on a published exam needs the publisher's permission, like its other details.
- **FR-027**: Cutoffs MUST be in falling order of score and not above the exam's total, when CLAOJ has all of its problems.
- **FR-028**: The exam page MUST hide cutoffs until the visitor asks for them. The result page MUST show them, with the highest one reached. For an exam of several days, the comparison MUST use the total of the best score of each day.
- **FR-029**: The system MUST NOT say that a cutoff was reached when CLAOJ does not have all of the original problems, when maximum scores are missing, or when an exam of several days has a day the student has not finished.

**Everywhere**

- **FR-030**: Everything MUST be usable on a phone and by keyboard, in Vietnamese and English, in light and dark, with clear messages while loading, when there is nothing to show and when something fails.
- **FR-031**: Pages shown to guests MUST contain nothing about any attempt.
- **FR-032**: Exams, problems, contests and submissions MUST work as before for everyone who is not in an attempt.

### Key Entities

- **Attempt**: one student, one exam, its day if the exam has several, a mode, a start, a time limit, an end, and whether it ended by itself or by choice. Keeps the list of problems and maximum scores it started with.
- **Attempt result**: for each problem, the submission that counted, its score, its time, the number of submissions, and whether the problem had been solved before. The total is the sum.
- **Exam problem** (extended): gets an optional maximum score.
- **Cutoff**: the name of a prize and the lowest score that earned it; belongs to an exam.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A student goes from an exam's page to a running attempt in under 30 seconds.
- **SC-002**: In a check of every place in FR-012, as the student, another student and a guest, no result of a running exam mode attempt can be found or worked out.
- **SC-003**: The remaining time shown on two devices differs by at most 2 seconds.
- **SC-004**: After an attempt ends, all judged results are visible within one minute, and points, streak and solved counts match those of the same submissions made outside an attempt in 100% of test cases.
- **SC-005**: Every submission received before the end counts, and none received after it does.
- **SC-006**: Results of 200 attempts ending within the same minute appear within one minute, while the rest of the site stays as fast as usual.
- **SC-007**: In the first two months, at least 100 students finish an attempt with at least one submission, and at least 30% of them start a second one.
- **SC-008**: In the first two months, at least 60% of started attempts have a submission in their second half, which shows that students stay with them.

## Assumptions

What was found on 2026-12-29:

- The exam library stores a duration of up to 24 hours for an exam, its days, and the original number of problems. It does not store maximum scores or cutoffs, or say whether the duration is for one day or all of them; no exam is published yet, so FR-004 can settle this without correcting any.
- Virtual contests already give a timer with instant results. Contests need start and end dates and appear in the contest list, so exams stay separate from them, as decided for the library.
- Results reach people through many separate places on CLAOJ (profiles, statistics, achievements, streaks, submission lists, live updates). Planning should start from a complete list of them, because FR-012 is the largest part of the work.

Chosen as defaults:

- The Vietnamese names are "Thi thử" for a mock exam, "Luyện tập" for practice mode and "Như thi thật" for exam mode.
- The clock never pauses, as in the real exam.
- Attempts are private. Students can compare with their own past attempts, with cutoffs, and with the others only as a percentage (FR-036).
- The mode is honest practice, not a supervised exam: nothing stops a student from using a second account or reading a statement beforehand.
- The best attempt, in either mode, is the one with the highest total; for equal totals, the shorter one.
- Exams that CLAOJ has only in part can be sat; the start screen says so.
- Attempts are kept as long as the account exists and are part of its data export.

Depends on:

- The exam library being released, with durations entered for the exams that matter most.

Out of scope:

- The learning loop: links with lesson tracks, suggested lessons, exams suggested by users, and exams assigned to a class (phase 3).
- Scoreboards, rankings and sharing of attempts.
- Mock exams at a fixed time for many people together; contests already do this.
- Supervision and detection of cheating beyond what CLAOJ already does.
- Teams, and extra time for single students.
- Medal statistics or cutoffs taken from other sites automatically.

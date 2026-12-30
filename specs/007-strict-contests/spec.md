# Feature Specification: Strict Contests and Results After the Contest

**Feature Branch**: none created by this spec

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description (translated from Vietnamese): "Change the contest logic. (1) While active in a rated contest, or in a contest set to strict mode (new), apply the strict limits of an exam in realistic mode, but allow logging out and score by the contest's own settings; mark the contests tab as an exam does, lead it to the contest, and warn before joining. (2) While active in a contest that is neither rated nor strict, also mark the tab and lead it to the contest. (3) Only one contest or one exam may be active at a time. (4) Let a contest show results only after it ends, as a realistic exam does, with a choice between the best and the last submission, last by default; pretests are then ignored and their settings hidden. (5) The page of a submission shows the same bar as the problem page when its problem is in the contest or exam. (6) The page of any submission shows the problem's name and link more clearly. (7) The bar also shows the time left in a contest, and says so when the participation is virtual. Check the present behaviour and cover what is missing."

Mock exams (`specs/006-mock-exam`) already keep a student inside the exam and hold results back until its end. This feature gives contests the same two abilities, as two separate settings, and makes the way back to a running contest as clear as it is for an exam.

Words used below:

- **Participation**: one person's entry in one contest. It is **live** (during the contest), **virtual** (a run of their own after the contest has ended) or **spectating** (editors and testers, or someone whose personal time in the contest is over).
- **Active contest**: the contest a person has entered and not left, while the time of their participation is running. A person who left is no longer active, although their entry stays on the scoreboard.
- **Strict contest**: for a given participant, a contest that keeps them inside it while active (FR-005). FR-002 and FR-003 say when that is.
- **Delayed results**: the contest setting that hides results until the contest is over (FR-024).
- **Result**: as in the mock exam spec: verdict, points, test cases, time and memory used, judge feedback, or any mark, count or total that changes because of it. A compile error is not a result.
- **Organizers**: the authors and curators of a contest and staff who may edit it. **Testers** are named per contest.
- **The bar**: the strip above a problem that names the running contest or exam and leads back to it.

## Clarifications

### Session 2026-12-29

- Q: Who finds an unlisted contest in a list? → A: Only people who joined or registered for it, and those who run it, with or without a password. Everyone else needs its address.
- Q: How are problems of an exam added to a contest? → A: In the same search box as problems. An exam is marked with its number of problems, and picking it adds all of them.
- Q: May a participant come back after leaving a strict contest before its end? → A: No. Leaving is final; what was submitted still counts.
- Q: Is a virtual run of a rated or strict contest strict? → A: The participant chooses when starting the run, also when strict mode is on.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Stay inside a rated or strict contest (Priority: P1)

A student wants to join a rated contest. Before entering, they read that the rest of CLAOJ closes while they are in it, and confirm. From then on only the contest, its problems, their own submissions in it and their account settings open; anything else leads back to the contest. The contests tab is marked and leads to the contest.

**Why this priority**: Fairness matters most where ratings are at stake, and this is the main request.

**Independent Test**: Join a rated contest, try to open pages from every area of the site, then wait for the end and check that they all open again.

**Acceptance Scenarios**:

1. **Given** a running rated or strict contest, **When** a student chooses to join, **Then** a message names what closes, how long it lasts, what leaving means and that logging out stays possible, and nothing starts until they confirm.
2. **Given** that message, **When** the student cancels, **Then** they are not entered and no participation exists.
3. **Given** an active strict contest, **When** the student opens a page that is not part of it, **Then** they land on the contest page with a short explanation.
4. **Given** an active strict contest, **When** the student looks at the navigation on a computer or a phone, **Then** the contests tab is marked as an exam's tab is, and leads to the contest.
5. **Given** an active strict contest, **When** the student logs out, **Then** it works, the clock goes on, and after logging in again they are still in the contest with the same limits.
6. **Given** an active strict contest, **When** their time ends, **Then** every page opens again without logging in anew.
7. **Given** a contest that is not rated, **When** an organizer turns strict mode on, **Then** it behaves the same way.
8. **Given** an active strict contest, **When** the student chooses to leave, **Then** they are told that they cannot come back and that their submissions still count, and leave only after confirming; joining again is then refused with that reason.
9. **Given** an ended contest that is rated or has strict mode, **When** a student starts a virtual run, **Then** they choose whether it is strict, and only a strict run closes other pages.
10. **Given** an organizer or tester who enters as a spectator, **When** they open other pages, **Then** nothing is closed to them.

---

### User Story 2 - Only one thing at a time (Priority: P1)

A student who is active in a contest or an exam cannot enter another one. They are told which one is running and get a link to it.

**Why this priority**: The marked tab, the clock and the strict limits only make sense with a single active contest or exam. Today, joining a second contest silently replaces the first.

**Independent Test**: With a contest active, try to join another contest, start a virtual run and start an exam; repeat with an exam active, and with two devices at the same moment.

**Acceptance Scenarios**:

1. **Given** an active contest, **When** the student tries to join another contest or start a virtual run, **Then** it is refused with the name of, and a link to, the active one, and no trace of a second participation remains.
2. **Given** an active contest, **When** the student tries to start an exam, **Then** it is refused in the same way, and vice versa.
3. **Given** an active virtual run, **When** the student chooses to join the same contest again, **Then** they return to the running one; no second run starts.
4. **Given** two devices, **When** two contests, or a contest and an exam, are entered at the same moment, **Then** exactly one becomes active.
5. **Given** a student registered for a contest that begins while they are active elsewhere, **When** it begins, **Then** they are not entered, get a reminder, and can join once they are free.

---

### User Story 3 - Find the way back to an active contest (Priority: P2)

A student in an ordinary contest browses the site freely. The contests tab is marked and leads straight to their contest. Above each of its problems, the bar shows the contest, the time left and, for a virtual run, that it is virtual.

**Why this priority**: Useful in every contest, but nothing is unfair without it.

**Independent Test**: Join an unrated, non-strict contest, live and then virtually, and check the tab, the list of contests and the bar.

**Acceptance Scenarios**:

1. **Given** an active contest that is not strict, **When** the student uses the contests tab or opens the list of contests, **Then** they reach the contest, and other pages open as usual.
2. **Given** an active contest, **When** the student opens one of its problems from any place, **Then** the bar shows the contest, the time left and links to its problems and scoreboard.
3. **Given** a virtual run, **When** the bar is shown, **Then** it says "virtual participation" and counts down the student's own time, not the contest's.
4. **Given** a student without an active contest, **When** they use the contests tab, **Then** they see the list of contests, as today.

---

### User Story 4 - A contest that shows results only at the end (Priority: P2)

An organizer prepares a contest like the real HSG exam: participants submit without seeing results, and the last submission of each problem counts. The organizer turns on delayed results. The scoring choice appears with "last submission" selected, and the pretest settings disappear.

**Why this priority**: Makes a new kind of contest possible, and is separate from strict mode. It is the largest part of the work.

**Independent Test**: Run a contest with delayed results, submit right and wrong solutions, and look for any difference as the participant, another participant, an organizer and a guest. End the contest and compare the scores with ones worked out by hand.

**Acceptance Scenarios**:

1. **Given** the contest form, **When** the organizer turns on delayed results, **Then** a choice between last and best submission appears with last selected, and every pretest setting is hidden, those of single problems included.
2. **Given** a running contest with delayed results, **When** a participant submits, **Then** they see that it was received, or the compile error, and nothing else about how it did.
3. **Given** the same contest, **When** anyone opens the scoreboard before the end, **Then** it shows no score, time, rank or colour that depends on a result.
4. **Given** the contest has ended, **When** a participant opens it a minute later, **Then** all judged results are shown and the scoreboard follows the contest's format and the chosen submission.
5. **Given** "last" is chosen and a student submitted a full solution, then a worse one, **When** results appear, **Then** the worse one counts; with "best", the better one does.
6. **Given** a virtual run of such a contest, **When** the student's own time ends, **Then** the results of that run appear.

---

### User Story 5 - Read a submission in context (Priority: P2)

On the page of a submission, the first thing to read is which problem it is for: its name, large and linked. If the problem belongs to the contest or exam the student is in, the same bar as on the problem page is above it.

**Why this priority**: Small and independent; students open this page after every submission.

**Independent Test**: Open submissions made in practice, in a running contest, in an ended contest and in an exam, on a phone and on a computer.

**Acceptance Scenarios**:

1. **Given** any submission, **When** its page opens, **Then** the problem's name is the main heading and links to the problem; the submission's number, author, time and language come after it.
2. **Given** a submission to a problem of the active contest or running exam, **When** its page opens, **Then** the bar looks and works as on the page of that problem, with the time left.
3. **Given** a submission made in a contest that is over, **When** its page opens, **Then** the bar names and links the contest without a clock.
4. **Given** a very long problem name on a phone, **When** the page opens, **Then** the name wraps and nothing is cut off.

---

### User Story 6 - Make a contest from an exam (Priority: P3)

An organizer who builds a contest often wants all the problems of a past exam. In the problem search of the contest form they type the exam's name, see the exam marked as an exam with its number of problems, and add all of them at once.

**Why this priority**: It saves work for organizers, but they can already add the problems one by one.

**Independent Test**: In the contest form, search for an exam that shares one problem with the contest, add it, and save.

**Acceptance Scenarios**:

1. **Given** the contest form, **When** the organizer types part of an exam's name, **Then** matching exams appear in the same list as problems, each marked as an exam and with its number of problems.
2. **Given** an exam in the results, **When** the organizer picks it, **Then** all its problems are added at the end in the exam's order, with the exam's scores, and the form says how many were added.
3. **Given** a contest that already has one of the problems, **When** the exam is added, **Then** that problem stays as it is and is not added twice, and the form says so.
4. **Given** an exam was just added, **When** the organizer undoes it, **Then** only the problems it added are removed.
5. **Given** problems added from an exam, **When** the organizer looks at the list, **Then** each of them names the exam until the form is closed.

---

### User Story 7 - Contests that are not for everyone (Priority: P3)

An organizer gives a contest only to people who get its address, so it stays out of the public list. People who browse the list see at a glance which contests need a password or are private, and can hide those.

**Why this priority**: Passwords and private contests exist already; this makes them easier to tell apart and keeps the list clean.

**Independent Test**: Make a contest unlisted with a password. Look for it as a guest and as a student before and after joining.

**Acceptance Scenarios**:

1. **Given** an unlisted contest with a password, **When** a student who has not joined opens the list, **Then** it is not there; with its address they can open it, enter the password and join.
2. **Given** they joined it, **When** they open the list, **Then** it is there, marked as unlisted.
3. **Given** the list, **When** it holds contests with a password and private ones, **Then** each has an icon that says which it is.
4. **Given** the list, **When** the reader hides private and password contests, **Then** none is shown, the pages and the total follow, and the choice is still there on the next visit.

---

### Edge Cases

- **Registered in advance**: people registered for a contest are entered when it begins, without pressing "join". They get the same warning when registering. If strict mode or rating was turned on after they registered, their first page in the contest explains it.
- **The contest becomes strict or rated, or stops being so, while it runs**: the change applies at once to live participants, and they are told on the next page they open.
- **Personal time limits**: in a contest where each person has, say, 3 hours within a week, limits and clock follow that person's time. Delayed results still wait for the end of the whole contest, as others are still working.
- **Entering again after the personal time is over**: the person is a spectator, without strict limits. Results stay hidden.
- **The end of the contest is moved**: clocks, limits and the release of results follow the new end. Results that were already shown are not hidden again.
- **Leaving by closing the browser, losing the connection or logging out**: this is not leaving; the person is still in the contest when they return.
- **Entered automatically and not wanting to take part**: the person can leave, which is final as for everyone in a strict contest.
- **The contest becomes strict after someone left it**: they may come back once, as leaving was not final when they did.
- **Strict mode is turned on during a virtual run that was started as not strict**: that run stays as it was chosen.
- **Leaving a contest with delayed results**: does not show results earlier. For a virtual run, leaving ends the run, so its results appear.
- **Submitting to a contest's problem outside the participation** (after leaving, or as a spectator) while a contest with delayed results runs: the result is hidden until the same moment, or it would tell what the earlier ones got.
- **Judging still under way at the end**: a submission received in time counts. The scoreboard says that results are incomplete until all have arrived.
- **Last submission did not compile, was cancelled or failed through a fault in CLAOJ**: the last one before it that was judged counts.
- **Limit on the number of submissions per problem**: works as today; hidden submissions count towards it.
- **Rejudging during the contest**: allowed; the new result stays hidden too.
- **Disqualification or ban during a strict contest**: the usual rules apply. Someone who may no longer open the contest is not active in it, so nothing leads them back to a page they cannot see.
- **The contest is hidden or deleted while people are in it**: they stop being active, and the site opens.
- **A student in a strict contest whose contests tab is missing or in a menu** (the navigation is edited by staff): the way back to the contest is still shown.
- **Staff viewing the site as a student**: they do not get that student's limits, as with exams.
- **Staff who take part live**: they have the same limits as everyone, the admin pages included, as with exams.
- **The device's clock is wrong**: the time left follows the server.
- **The active contest cannot be determined** (connection problems): no page is closed because of it, and the site keeps working.
- **People inside a rated contest when this feature is released**: the limits apply from then on, with the explanation on their next page.

## Requirements *(mandatory)*

### Functional Requirements

**Strict contests**

- **FR-001**: Organizers MUST be able to turn strict mode on or off for a contest. It MUST be off by default and for all existing contests.
- **FR-002**: The strict limits MUST apply to live participants of rated contests and of contests with strict mode on, and to virtual participants who chose them (FR-003). For a rated contest the form MUST show that the limits apply anyway.
- **FR-003**: When starting a virtual run of a contest that is rated or has strict mode on, the participant MUST choose whether the strict limits apply to that run. "Not strict" MUST be preselected. The choice MUST NOT change during the run, and each new run asks again.
- **FR-004**: Spectators MUST NOT have strict limits.
- **FR-005**: While active in a strict contest, the website MUST let the participant open only: the pages of that contest (problems, scoreboard, announcements, clarifications, statistics), the statements of its problems, their own submissions made in it, and their account settings. Any other page MUST lead to the contest page and say why. As for exams, this is a limit of the website: the server does not refuse other requests because of it.
- **FR-006**: During an active strict contest, the participant MUST NOT see topics, editorials, comments, links to exams, or other people's source code for its problems, whichever way they ask. All of these MUST return, as far as the contest's settings allow, when their participation ends.
- **FR-007**: Logging out MUST stay possible during a strict contest. It MUST NOT stop the clock or end the participation.
- **FR-008**: Strict mode MUST NOT change scoring, the scoreboard's visibility, submission limits, clarifications or any other contest setting.
- **FR-009**: Announcements and answers to clarifications MUST reach participants of a strict contest without them having to open a closed page.
- **FR-010**: During a strict contest, the code editor MUST start empty (with the usual template) for each of its problems and keep what is typed from then on, as during an exam.
- **FR-011**: Leaving a strict contest before its end MUST be final: the person MUST NOT enter it again, not even as a spectator, while it runs. Submissions already made MUST still count, and the entry stays on the scoreboard. Leaving MUST ask for confirmation and say all this. After the contest has ended they may start virtual runs like anyone else. Leaving any virtual run ends that run. In a contest that is not strict, leaving and coming back MUST work as today.

**Warning before joining**

- **FR-012**: Before a person enters a strict contest from any place that offers it, live or virtually, or registers for one, the system MUST say which pages close, for how long, what leaving means, and that logging out is possible. It MUST enter them only after they confirm.
- **FR-013**: For a contest with delayed results, the same message MUST say when results appear and which submission counts. A contest that is neither strict nor has delayed results MUST be joined as today, except that a virtual run MUST be confirmed, as its clock starts at once.
- **FR-014**: The list of contests and the contest page MUST mark contests as strict and as having delayed results, visible before joining and to guests.

**One contest or exam at a time**

- **FR-015**: A person MUST have at most one active contest or running exam, counting live, virtual and spectating participations. This MUST hold for requests made at the same moment and for automatic entry of registered people.
- **FR-016**: A refused attempt to enter MUST name and link what is running, and MUST NOT leave a participation, change the number of participants or use up a virtual run. The refusal of FR-011 MUST NOT either.
- **FR-017**: Joining the contest that is already active MUST lead back into it, and MUST NOT start another virtual run.
- **FR-018**: A registered person who is active elsewhere when the contest begins MUST NOT be entered or appear on its scoreboard. They MUST get a reminder and be able to join later while the contest runs.
- **FR-019**: A contest whose time is over for the person, or that they left, MUST NOT stop them from entering another contest or an exam.

**Navigation**

- **FR-020**: While a contest is active, strict or not, the contests tab MUST be marked in the way the exams tab is during an exam, on phones too, with a text equivalent for screen readers.
- **FR-021**: While a contest is active, the contests tab and the list of contests MUST lead to the page of that contest. Other pages about contests MUST stay open unless the contest is strict.
- **FR-022**: During a strict contest the navigation MUST offer only what FR-005 leaves open, and always a way back to the contest.
- **FR-023**: When the contest stops being active, on this or another device, the mark and the redirection MUST disappear within one minute without reloading the page.

**Delayed results**

- **FR-024**: Organizers MUST be able to turn on delayed results for a contest, independently of strict mode and rating. It MUST be off by default and for all existing contests.
- **FR-025**: With delayed results, organizers MUST choose whether the last or the best submission of each problem counts; last MUST be preselected. Without delayed results the choice MUST NOT be shown and scoring MUST stay as it is today.
- **FR-026**: With "last", the contest's format MUST score each problem as if the last counted submission were the only one, including its time and penalties. With "best", the format MUST work as it does today.
- **FR-027**: Submissions that did not compile, were cancelled or could not be judged because of a fault in CLAOJ MUST NOT count as the last submission.
- **FR-028**: With delayed results, all pretest settings MUST be hidden and ignored: every submission is judged on all tests. Pretest settings that were already stored MUST be kept, and work again if delayed results are turned off.
- **FR-029**: Until results are due, no result of a submission made in the contest MUST be visible or possible to work out, by the participant or anyone else, organizers and staff included. This MUST hold in every place that FR-012 of the mock exam spec lists, and also on the scoreboard, in the contest's statistics and its list of participants, in solved marks and acceptance rates on the contest page, and in downloads of the scoreboard.
- **FR-030**: The participant MUST see that a submission was received, when, for which problem, in which language, and a compile error if there is one. Organizers MUST see the submission, its source code, and that its result is held back.
- **FR-031**: Results of live participations and spectators MUST be released when the contest ends for everyone. Results of a virtual run MUST be released when that run ends.
- **FR-032**: All results that are judged by then MUST appear within one minute after the release is due. Points, solved counts, streaks, achievements and statistics MUST then be what they would have been without the delay, dated by when the submission was made.
- **FR-033**: While results are hidden, the scoreboard MUST say so and when they are due. It MAY list participants, in an order that does not depend on results.
- **FR-034**: A contest MUST NOT be rated while any of its live results is still hidden or being judged; whoever tries MUST be told why.
- **FR-035**: Turning delayed results on or off and changing which submission counts MUST be refused once the contest has a submission, with a clear reason.
- **FR-036**: A submission by a participant to a problem of a running contest with delayed results MUST be hidden until the same moment even when it does not count in the contest. Submissions of organizers and testers who only spectate MUST be judged and shown to them as today, so that they can check the tests.

**Settings**

- **FR-037**: The new settings MUST be available wherever a contest is created or edited, including contests of an organization, and MUST be copied when a contest is cloned.
- **FR-048**: The problem search of the contest form MUST also find exams by name, wherever the form is used, and MUST mark each one as an exam with its number of problems.
- **FR-049**: Picking an exam MUST add every problem of it that the organizer may see and that the contest does not have yet, in the exam's order, each with its score in the exam or 100 without one. Problems already in the contest MUST NOT change. The form MUST say how many were added and how many were there already, and offer to undo it.
- **FR-050**: Problems added from an exam MUST be ordinary contest problems afterwards: they can be edited, moved and removed one by one, and later changes to the exam MUST NOT change the contest.
- **FR-051**: Organizers MUST be able to make a contest unlisted. It MUST be off by default and for all existing contests. An unlisted contest MUST NOT appear in the list of contests, the calendar, an organization's contests, profiles, feeds of comments, statistics or the sitemap, except to people who joined or registered for it, those who run it, and staff who see every contest. Its address MUST work for everyone who may see the contest.
- **FR-052**: The list of contests and the contest page MUST mark contests that need a password, are private, or are unlisted, each with its own icon and a text for screen readers.
- **FR-053**: The list of contests MUST let the reader hide private and password contests. They MUST be shown by default, and the choice MUST be remembered in the browser.

**The bar and the page of a submission**

- **FR-038**: On every problem of the active contest, the bar MUST show the contest's name with a link, links to its problems, scoreboard and list of submissions, and the time left, however the page was reached.
- **FR-039**: The time left MUST be the person's own (personal limit or virtual run), be decided by the server, and be announced to screen readers at 15, 5 and 1 minutes before the end.
- **FR-040**: For a virtual run the bar MUST say that the participation is virtual, and for a spectator that they are spectating.
- **FR-041**: When the time ends while the page is open, the bar MUST say so and link to the contest.
- **FR-042**: The page of a submission MUST show the same bar as the page of its problem when that problem is in the active contest or running exam, whether or not the submission itself counts there. It MUST NOT show the bar of an exam or contest that the problem is not part of.
- **FR-043**: For a submission made in a contest that is not active for the viewer, the bar MUST name and link the contest, without a personal clock, if the viewer may open that contest. Otherwise there MUST be no bar.
- **FR-054**: The list of submissions of a contest MUST show the bar of that contest, with the clock while the contest is active for the viewer, and mark the link that leads to it as the current page. During a strict contest the link MUST lead to the participant's own submissions, and the list MUST show no others whatever filter is used.
- **FR-055**: After a contest has ended, participants MUST still find their own submissions in every list of submissions, also for problems that are not public.
- **FR-056**: While results are hidden, the scoreboard and the list of participants MUST NOT show a score or a rank that looks like a result.
- **FR-057**: Someone whose own time in a running contest is over MUST be told so where the contest is listed and on its page, and MUST NOT be offered to take part again; they may watch. Countdowns MUST follow the server's clock.
- **FR-058**: In a contest that uses clarifications, participants MUST be able to ask the organizers from the contest's page while they take part and the contest runs, and to read their own questions and all public answers there. The bar of the contest MUST lead to them. Contests that do not use clarifications, and virtual runs, take no questions.
- **FR-059**: Authors and curators of the contest MUST get a notification of a new question, at most one until they read it. The asker MUST get one of the answer; a public answer while the contest runs MUST reach every participant. Nobody but the organizers may learn who asked.
- **FR-060**: While a contest that uses clarifications runs, nobody without the right to override comment locks may write or edit comments on its page; those who are in it, also in a virtual run, may not on the pages of its problems either. Existing comments stay readable where they were. The page MUST say so and point to the clarifications.
- **FR-061**: Every question MUST also be sent by mail to a configured mailbox. One person may have at most 10 unanswered questions in a contest.
- **FR-062**: The contest's page MUST say when others can see the scoreboard, as the contest is set.
- **FR-063**: The formats `ioi`, `ioi16` and `ecoo` and the order of ties MUST follow v1. Stored scores of ended contests are not recomputed; a contest in one of these formats that runs during the release needs all its submissions rescored, or its participants are scored by different rules.
- **FR-044**: The page of any submission MUST show the problem's name as its most prominent heading, linked to the problem, with the problem's code beside it. The submission's number and result MUST remain visible without scrolling on a phone.
- **FR-045**: The link to the problem MUST keep the contest it was submitted in, as today.

**General**

- **FR-046**: Everything MUST be usable on a phone and by keyboard, in Vietnamese and English, in light and dark, with clear messages while loading and when something fails.
- **FR-047**: Contests that are neither rated nor strict and have no delayed results MUST work as before, apart from FR-015 to FR-021 and the bar. Mock exams MUST work as before, except that FR-016 and FR-042 apply to them.

### Key Entities

- **Contest** (extended): gets strict mode, delayed results, and which submission counts (last or best; only used with delayed results).
- **Participation**: one person's live, virtual or spectating entry in a contest, with its own start and end, whether the person left it for good, and for a virtual run whether it is strict.
- **Active contest or exam**: at most one per person; decides the marked tab, the bar, the clock and the limits.
- **Held submission** (extended): a submission whose result waits, now for the end of an exam, a contest or a virtual run.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a check of every area of the site during a strict contest, 100% of the pages outside FR-005 lead back to the contest, and 100% open again after it ends.
- **SC-002**: In 100 trials of entering two contests, or a contest and an exam, at the same moment, exactly one is active each time and no stray participation remains.
- **SC-003**: From any open page, a person in a contest returns to it in one step on a computer and at most two on a phone.
- **SC-004**: In a check of every place in FR-029, as the participant, another participant, an organizer and a guest, no result can be found or worked out before it is due.
- **SC-005**: For each contest format, with "last" and with "best", the final scoreboard matches one worked out by hand in 100% of test cases.
- **SC-006**: After a contest with 300 participants and 3,000 held submissions ends, all judged results and the final scoreboard are visible within one minute, while the rest of the site stays as fast as usual.
- **SC-007**: The time left on two devices differs by at most 2 seconds.
- **SC-008**: Nobody enters a strict contest by their own action without having confirmed the warning.
- **SC-009**: Nobody who left a strict contest is active in it again before it ends.
- **SC-010**: Scoreboards of existing contests are the same before and after the release.

## Assumptions

What was found on 2026-12-29:

- Joining a second contest replaces the active one without a word. A contest and an exam already exclude each other, except that a join refused at the last moment can leave a participation behind.
- Joining an ended contest always starts a new virtual run, even while one is running.
- Registered people are entered automatically when a contest begins, unless it needs an access code or has personal time limits. If they are busy in another contest they still get an entry on the scoreboard.
- Leaving a contest keeps the entry and lets the person return to a live contest. A virtual run cannot be resumed after leaving.
- The bar appears above a problem only when it was opened from the contest, and has no clock. The page of a submission shows a contest's bar without a clock, and the exam's bar even for problems that are not in the exam.
- The page of a submission has the submission's number as its heading, and shows only the problem's code, in small type.
- Results of exams are held back at a single point, so that every page and count is right without knowing about it. Contests can use the same way.

Chosen as defaults:

- The Vietnamese names are "Nghiêm ngặt" for strict mode, "Hiện kết quả sau kỳ thi" for delayed results and "Tham gia ảo" for a virtual participation.
- Strict mode and delayed results are separate: a contest may have either, both or none. A rated contest does not get delayed results by itself.
- Organizers do not see hidden results either, as in exams. They can check their tests by submitting as spectators.
- "Rated" means the contest is marked as rated, whether or not a particular participant's rating will change.
- Strict mode is a help to stay focused and honest, not supervision: a second account, a second device or logging out can get around it.

Depends on:

- Mock exams (`specs/006-mock-exam`) being released first, as this feature extends them.
- Nothing to apply by hand: the settings are stored apart from the inherited contest data (see research.md).

Out of scope:

- Supervision such as full-screen checks, camera, or detecting a change of window.
- Finishing a live contest early to see results sooner.
- Changes to rating calculation, or to pretests in contests without delayed results. Contest formats change only where they differed from v1 (`ioi`, `ioi16`, `ecoo` and the order of ties, FR-063).
- Changes to the modes or scoring of mock exams.

# Feature Specification: Easier for Learners, Teachers and Older Administrators

**Feature Branch**: `acsfid/ux-review`

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description: "Review and improve UX/UI for the common users of the site: students practising exam papers, students practising by type of problem, primary and lower secondary pupils new to the site, people who want to create an organization and run a class, people who want to contribute problems and exams, and administrators with little computer experience, such as older teachers. Check whether each goal takes too many actions, whether buttons are arranged clearly and look like what they do, and whether important information is easily missed."

A reviewer used the site in a browser as each of these people and recorded 25 findings ([review.md](review.md)). This feature fixes those that block or mislead someone. Flows that the review found good are not changed.

## Clarifications

### Session 2026-12-30

Decided with sensible defaults, as the site's owner asked for this to be done without questions. Each can be changed later.

- Q: May the administrator of an organization list it and open it for joining? → A: Yes. FR-028 of spec 008 says the organization is "unlisted and closed until its administrator changes that", but the site refused it. Name, short name and number of members stay with site staff, as in v1.
- Q: Does an accepted request also give the right to create problems and contests in the organization? → A (the site's owner): Private contests made of problems that are already there: always, for every organization. Own problems: only if the request asks for it and an administrator accepts it, or later through a request of its own with a reason. A request that does not ask for own problems is accepted by itself.
- Q: May an organization with the right to create problems use its own checkers and graders? → A (the site's owner): Yes, and manage their files on its problems. Python checkers and `custom_judge` are left out for safety: the judge runs them in its own process as root, where they can read the tests of every problem and the judge's key.
- Q: Who benefits from the right to create problems? → A: The organization has it, not a person: each of its administrators may use it, and loses it when they stop administering it.
- Q: Which requests are not accepted by themselves although they do not ask for own problems? → A: Those of a person whose earlier request was declined, and those that a reviewer has sent back for changes. Otherwise a refusal could be passed by sending again.
- Q: What does a suggested exam earn? → A (the site's owner): 5 points first, then each problem in it as a suggested problem; a problem that was already on the site earns nothing. The 5 count once the exam is public, as every other source does.
- Q: Which problem is "the next one" after a correct answer? → A: The next unsolved problem of the list the person came from: a filtered problem list or an exam. Without such a list, the way back to the problems is offered.
- Q: Which languages does a new problem allow? → A: All, as a problem without any cannot be solved. The author can remove some.
- Q: Which fields of the contest form are "advanced"? → A: Everything a first contest does not need: rating, scoreboard, details, other settings, tags and staff. Nothing is removed.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run an organization after it is approved (Priority: P1)

A teacher's request was accepted. They find the organization again, let pupils in, and make it visible, without help from staff.

**Why this priority**: Today the management page fails as soon as no request is waiting, and the owner cannot find the organization; the goal cannot be reached.

**Independent Test**: As the administrator of an unlisted organization without members, find it from the list of organizations, manage it, copy the address for pupils, accept one, and list the organization.

**Acceptance Scenarios**:

1. **Given** no waiting request, **When** the administrator opens the management page, **Then** it shows an empty list, not an error.
2. **Given** a person who administers an organization, **When** they open the list of organizations or their user menu, **Then** the way to it is there, also when it is unlisted and they are not a member.
3. **Given** their own organization page, **Then** managing it is the main action, not asking to join.
4. **Given** a waiting request to join, **Then** the administrators get a notification, the overview counts it, and the list shows the reason with named buttons to accept and decline.
5. **Given** the member list, **When** the administrator wants to invite pupils, **Then** they can copy the address of the organization, with a sentence on what pupils do there.
6. **Given** the settings, **When** the administrator changes "open" or "unlisted", **Then** it is saved. Fields only staff may change are visibly locked and say so. A failed save says why.
7. **Given** an administrator of an organization without the right to create problems, **Then** the page says that it is separate and links to the request for it (story 6).

### User Story 2 - A first visit that leads somewhere (Priority: P1)

A pupil of eleven opens the site for the first time, finds where to begin, and understands what the site tells them.

**Independent Test**: As a guest, reach the first lesson from the home page in one tap; sign in with a wrong password and with an unconfirmed address.

**Acceptance Scenarios**:

1. **Given** a guest or a user who has not joined the course, **When** they open the home page, **Then** it offers the first lesson. **Given** no published lesson, **Then** nothing is offered.
2. **Given** a failed sign-in, **Then** the reason is in the language of the page, and an unconfirmed address comes with a way to send the mail again.
3. **Given** any page, **Then** help is a named entry with a question mark, and support has one name everywhere.
4. **Given** the result of a submission, **Then** the number of passed tests and the points have different names.
5. **Given** the Vietnamese site, **Then** the state of an organization, its short description and the loading editor show no English words or formatting marks.

### User Story 3 - Keep going while practising (Priority: P1)

A student chooses a topic, solves a problem and moves on, without choosing the topic again.

**Independent Test**: Filter by a topic, open a problem, go back, and find the filter; solve it and reach the next one of the topic in one action.

**Acceptance Scenarios**:

1. **Given** chosen filters, sorting or page, **When** the student opens a problem and goes back, reloads, or shares the address, **Then** the list is the same.
2. **Given** a correct answer to a problem opened from a filtered list or an exam, **Then** the main action is the next unsolved problem of it, by name.
3. **Given** another verdict, **Then** the main action is to correct the code and submit again. Comparing submissions is still there, but out of the way.
4. **Given** a contest or a running mock exam, **Then** nothing leads out of it.
5. **Given** filters without a result, **Then** the list says so and offers to reset them.
6. **Given** a running mock exam, **Then** problems show whether they were submitted in this attempt, not whether they were solved some day, and ending the exam cannot be mistaken for submitting one problem.
7. **Given** a phone, **Then** no texts of the contest list lie over each other.

### User Story 4 - Administrate without knowing the site by heart (Priority: P2)

An older teacher creates a problem and a contest, answers a request for help and changes a user.

**Independent Test**: Create a problem and arrive at its tests; create a contest seeing only what it needs; tell what every button in the lists does without pointing at it.

**Acceptance Scenarios**:

1. **Given** a new problem, **When** it is created, **Then** a message confirms it and the page for its tests opens. In the list it is on top.
2. **Given** a new problem, **Then** all languages are allowed from the start, and groups have their full names.
3. **Given** a new contest, **Then** name, times and problems come first, and what a first contest does not need is folded away. An error in a folded part opens it. The button says "create" also inside an organization.
4. **Given** a contest or problem that is hidden, **When** someone who may edit it opens it, **Then** the page says that others cannot see it, and links to the settings.
5. **Given** the lists of users and problems, **Then** editing is a named button, other actions are in a menu with names, and deleting is last and set apart.
6. **Given** a request for help, **Then** the messages and the reply come first, and deleting comes last.
7. **Given** the dashboard, **Then** requests for help are listed once.

### User Story 5 - Find one's own suggestions (Priority: P3)

**Acceptance Scenarios**:

1. **Given** a person who has suggested something, **When** they open the user menu, **Then** it links to their suggestions. For others it does not appear.

### User Story 6 - What an organization may create (Priority: P1)

A teacher asks for an organization. Without own problems it is there at once, and they set a contest for their class from problems of the site. Later they want to write their own problems and ask for that right, with a reason.

**Independent Test**: As a teacher without any permission, request an organization without own problems, open it, create a contest from public problems, ask for the right to create problems, have it accepted, and create a problem with tests.

**Acceptance Scenarios**:

1. **Given** the request form, **Then** it asks whether the organization wants to create its own problems, and says that this needs a review while the organization is otherwise created at once.
2. **Given** a request without own problems that meets the conditions, **When** it is sent, **Then** the organization exists, the requester administers it, and reviewers are told on the site, not by mail.
3. **Given** a request with own problems, **Then** it waits for a reviewer, who may accept the organization with or without this right.
4. **Given** any administrator of any organization, also of one that existed before, **When** they create a contest, **Then** it is private to that organization, never rated, and they may edit it, show it to the members and answer questions about it.
5. **Given** that contest, **When** they add a problem that is hidden or belongs to another organization, **Then** it is refused.
6. **Given** an organization without the right, **When** its administrator asks for it with a reason, **Then** the reviewers are notified as for other requests, and decide with a comment.
7. **Given** the right, **When** an administrator creates a problem, **Then** it is private to the organization, and they may edit it and its tests. They may also choose the checker and grader and manage their files. Python files that the judges run without a sandbox stay with site staff.
8. **Given** the right, **When** site staff takes it away, **Then** nothing is deleted, but the organization's administrators can neither create nor edit problems by it.

### User Story 7 - Arrange and name the navigation tabs (Priority: P2)

An administrator puts the tabs of the header in order by dragging them, as with the problems of a contest, and sees and changes the name of each tab in every language.

**Why this priority**: Typing order numbers is slow and easy to get wrong, and a new tab looked the same in every language.

**Independent Test**: Drag a tab, add a tab with a Vietnamese and an English name, and read the header in both languages.

**Acceptance Scenarios**:

1. **Given** the list of tabs, **When** a tab is dragged or moved with the arrow keys, **Then** the order is saved at once and the header follows within a minute.
2. **Given** tabs under a parent, **When** one is moved, **Then** it stays under that parent.
3. **Given** a new tab with a name in both languages, **When** a visitor changes the language, **Then** the tab shows the name of that language.
4. **Given** a tab without names, **When** it is one of the known tabs, **Then** its built-in translation is shown, otherwise its label.
5. **Given** another administrator added a tab meanwhile, **When** the order is saved, **Then** it is refused and the list is loaded again.

### Edge Cases

- A second request for the right while one waits, also by another administrator: refused, naming the one that waits. After a refusal: again after 7 days.
- The requester stops administering the organization before the decision: the request cannot be accepted.
- A waiting request for an organization from before this change: a reviewer decides, unless its author saves it again without asking for own problems.

- The remembered list no longer contains the problem, or belongs to another tab: offer the problem list, never a wrong "next".
- All following problems of the list are solved: say so and lead back to the list.
- Clipboard access is refused: the address can be selected and copied by hand.
- An address with unknown filter values: ignore them.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Lists that are empty MUST be answered and shown as empty, not as an error.
- **FR-002**: Organizations a person administers MUST be reachable from the list of organizations and the user menu, whether listed or not.
- **FR-003**: Administrators of an organization MUST be able to change whether it is listed and open. Changing its name, short name or number of members MUST stay with site staff, and so does opening one with a member limit, as joining an open one passes the limit.
- **FR-004**: Administrators of an organization MUST be notified of a request to join, and its overview MUST count waiting requests.
- **FR-005**: A request to join MUST show its reason and named actions; the address for pupils MUST be copyable from the member list.
- **FR-006**: The organization MUST tell an administrator without the right to create problems that it is separate, and where to ask.
- **FR-007**: The home page MUST offer the first lesson to people who have not joined the course, if there is one; the footer MUST link to the lessons.
- **FR-008**: Known sign-in errors MUST be shown in the page's language, with the next step where there is one.
- **FR-009**: Filters, sorting and page of the problem list MUST be in its address.
- **FR-010**: The page of a finished submission MUST offer one main next action that fits the verdict, and none that leaves a contest or mock exam.
- **FR-011**: A running mock exam MUST show progress of the attempt only.
- **FR-012**: Creating a problem MUST end at its tests, creating a contest at the contest, each with a confirmation.
- **FR-013**: Hidden problems and contests MUST be marked on their public page for those who can edit them.
- **FR-014**: Actions in the lists of users and problems MUST have visible names, with destructive ones set apart.
- **FR-015**: All texts MUST exist in both languages, and new controls MUST be usable on a phone and with the keyboard.

- **FR-016**: The request for an organization MUST ask whether it wants to create its own problems. Without that, and if the person qualifies, was never declined and the request was not sent back, the organization MUST be created at once. All limits on requests and the number of administered organizations still apply.
- **FR-017**: An organization created at once MUST be reported to the reviewers on the site only, with the request and its proof photo, so that they can look at it later.
- **FR-018**: Administrators of every organization MUST be able to create contests private to it, without a permission of their own, and to edit those they created while they administer it. Such a contest MUST stay private to the organization and MUST NOT be rated; if staff rate it, only staff edit it.
- **FR-019**: Into such a contest they MUST only put problems that are public, or private to the same organization and visible to them.
- **FR-020**: The right to create problems MUST belong to the organization. A reviewer of organization requests gives it when accepting the organization or a separate request with a reason of at least 30 characters, and can take it away.
- **FR-021**: With that right, administrators MUST be able to create problems private to the organization and to edit those they wrote or curate: statement, tests and visibility to members. They MUST be able to choose checkers and graders and to upload, replace and delete their files on these problems, as long as the judges run them in the sandbox. Python checkers, `custom_judge`, compiler flags and limits of these programs, unfiltered HTML, the organizations of the problem and limits above 10 seconds or 1 GB MUST stay with site staff.
- **FR-026**: Contest keys and problem codes that administrators of an organization choose without a permission of their own MUST start with the letters of its address and `_`, as in v1, because all share one list of names. The code of a deleted problem whose tests are still stored MUST be refused.
- **FR-022**: An organization MUST have at most one waiting request for the right, may ask again 7 days after a refusal, and one person MUST NOT send more than 3 in 24 hours.
- **FR-023**: Holders of today's site permissions MUST keep what they can do.
- **FR-024**: Navigation tabs MUST be put in order by dragging or with the arrow keys, within their parent, and saved at once.
- **FR-025**: The list of tabs MUST show the name visitors read in each language, and administrators MUST be able to change it for every tab, old or new.
- **FR-027**: Whoever suggested an exam MUST earn contribution points for it: 5 for the exam while it is public, and for each new problem in it what a suggested problem earns. Problems that were already on the site MUST earn them nothing. Administrators can change the 5 with the other values.

## Success Criteria *(mandatory)*

- **SC-001**: The owner of an approved organization reaches its management page from the home page in at most 3 actions (before: impossible).
- **SC-002**: The next problem of the same topic after a correct answer takes 1 action (before: 4).
- **SC-003**: A newcomer reaches the first lesson from the home page in 1 action (before: no way).
- **SC-004**: From "create" of a new problem to the page for its tests takes no further action (before: find the row, then an unnamed icon).
- **SC-005**: The parts of the contest form that are open at the start are at most half as long as before.
- **SC-006**: No existing function is removed, and no person sees or changes anything they could not before, except FR-003 and FR-016 to FR-021.
- **SC-007**: From sending a request without own problems to the first contest of the organization, no other person is needed.

## Assumptions

- The menu of the site is data that administrators edit; adding lessons there is up to them.
- The side rail of the problem page (F25 in the review) stays as it is: opening it by default takes space from the statement for everyone. The default of 100 points for a new problem stays too, as the review could not tell what the site's convention is.

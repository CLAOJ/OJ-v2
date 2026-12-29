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
- Q: Does an accepted request also give the right to create problems and contests in the organization? → A: No. That is a separate permission, today and in v1, and giving it to everyone who gets an organization is the site owner's decision. The page says so and names the way to ask.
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
7. **Given** an administrator without the permission to create problems or contests, **Then** the page says that it is separate and links to a request for it.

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

### Edge Cases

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
- **FR-006**: The organization MUST tell an administrator without the permission to create content that it is separate, and where to ask.
- **FR-007**: The home page MUST offer the first lesson to people who have not joined the course, if there is one; the footer MUST link to the lessons.
- **FR-008**: Known sign-in errors MUST be shown in the page's language, with the next step where there is one.
- **FR-009**: Filters, sorting and page of the problem list MUST be in its address.
- **FR-010**: The page of a finished submission MUST offer one main next action that fits the verdict, and none that leaves a contest or mock exam.
- **FR-011**: A running mock exam MUST show progress of the attempt only.
- **FR-012**: Creating a problem MUST end at its tests, creating a contest at the contest, each with a confirmation.
- **FR-013**: Hidden problems and contests MUST be marked on their public page for those who can edit them.
- **FR-014**: Actions in the lists of users and problems MUST have visible names, with destructive ones set apart.
- **FR-015**: All texts MUST exist in both languages, and new controls MUST be usable on a phone and with the keyboard.

## Success Criteria *(mandatory)*

- **SC-001**: The owner of an approved organization reaches its management page from the home page in at most 3 actions (before: impossible).
- **SC-002**: The next problem of the same topic after a correct answer takes 1 action (before: 4).
- **SC-003**: A newcomer reaches the first lesson from the home page in 1 action (before: no way).
- **SC-004**: From "create" of a new problem to the page for its tests takes no further action (before: find the row, then an unnamed icon).
- **SC-005**: The parts of the contest form that are open at the start are at most half as long as before.
- **SC-006**: No existing function is removed, and no person sees or changes anything they could not before, except FR-003.

## Assumptions

- The menu of the site is data that administrators edit; adding lessons there is up to them.
- The side rail of the problem page (F25 in the review) stays as it is: opening it by default takes space from the statement for everyone. The default of 100 points for a new problem stays too, as the review could not tell what the site's convention is.

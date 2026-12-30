# Feature Specification: Suggestions and Admin Overview

**Feature Branch**: none created by this spec

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "Rework the suggestion mechanism: (0) an admin overview of trends and of everything that waits for a decision, with mail and Discord notices, shortcuts, and a smaller overview for organization admins; (1) experienced users suggest problems with a very short form or a Polygon package; (2) they suggest whole exams the same way; (3) users request an organization; (4) the three entry points are visible to everyone, dimmed with the requirement for those who do not qualify, and out of the way of solving; (5) problem and exam suggestions share one page; (6) suggesting is quick and reviewers hear of it; (7) spam protection and file size limits that do not hinder people with many good suggestions."

Today only holders of a special permission can suggest a problem, through a form that asks for a code, points and limits, and nobody is told that a suggestion arrived. Exams cannot be suggested, and organizations can only be created by staff. Administrators visit several pages to find out what needs them.

This feature lets proven users contribute with little effort, and gives administrators one place that shows what is waiting.

**Terms**

- **Problem suggestion**, **exam suggestion**, **organization request**: material a user sends for a decision. None of them is a problem, exam or organization until a reviewer accepts it.
- **Reviewer**: a person with the permission to decide on that kind of request.
- **Cyan** starts at rating 1400 and **blue** at 1600, as the site colours names today.

## Clarifications

### Session 2026-12-29

- Q: Do the cyan and blue requirements count the current rating or the highest ever reached? → A: The current rating. Who drops below can send nothing new, but what they already sent stays valid.
- Q: What may the suggester do with the hidden draft after a suggestion is accepted? → A: See and edit it until it is published. Suggestions also carry contact details (such as mail, Discord, Facebook or Zalo), so that reviewers can reach the suggester when something is wrong.
- Q: What counts as cheating that waits on the dashboard? → A: Undecided reports of suspicious solving, and a reminder of rated contests that have ended without a plagiarism check.
- Q: Is reviewing one permission or two? → A: One new permission, "manage suggestions", covers problems and exams. Suggesters see and manage only what they suggested themselves.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Suggest a problem in a few minutes (Priority: P1)

A cyan user has a good problem. They open the suggestion page, type its name, drop in a PDF or paste the statement, and send. If they have tests, a solution or a Polygon package, they add those too. They can see later what became of it.

**Why this priority**: It is the core of the request, and brings in new problems without staff work.

**Independent Test**: As a user with rating 1400 and one rated contest, suggest a problem with only a name and a PDF, and find it under "my suggestions" as waiting.

**Acceptance Scenarios**:

1. **Given** an eligible user, **When** they enter a name and a PDF or a written statement and send, **Then** the suggestion is saved without asking for a code, points or limits.
2. **Given** an eligible user, **When** they choose a full Polygon package for Linux instead, **Then** nothing else is required, and the name is taken from the package.
3. **Given** a newcomer to writing problems, **When** they open the form, **Then** they find a short guide, a statement template they can insert, and an example of a test archive.
4. **Given** a test archive that does not follow the site's format, **When** they send it, **Then** it is accepted, with a note on what could not be recognised.
5. **Given** sending fails, **When** the user tries again, **Then** what they typed is still there and no second copy is created.
6. **Given** a waiting suggestion, **When** its author opens it, **Then** they can change or withdraw it. **When** another suggester opens its address or their own list, **Then** it does not exist for them.

---

### User Story 2 - Review a suggestion and turn it into a problem (Priority: P1)

A reviewer is notified, opens the suggestion, reads the statement and files, and accepts it. The site makes a hidden draft problem filled in from the material. The reviewer completes what is missing and publishes it as usual, or sends the suggestion back with a comment, or declines it.

**Why this priority**: Without it, suggestions pile up and staff copy everything by hand.

**Independent Test**: Accept one suggestion with a PDF and tests and one Polygon package, and compare the drafts with the material.

**Acceptance Scenarios**:

1. **Given** a suggestion with statement, tests, types and solution, **When** the reviewer accepts it, **Then** a hidden draft problem holds all of them, credits the suggester, and is opened for editing.
2. **Given** a Polygon package, **When** it is accepted, **Then** the draft is the one that the existing Polygon import would make.
3. **Given** tests that cannot be recognised, **When** the suggestion is accepted, **Then** the draft is still made, and the reviewer is told what to do by hand and can download the original file.
4. **Given** two reviewers with the same suggestion open, **When** both decide, **Then** only the first decision counts and the second reviewer is told.
5. **Given** a suggestion that needs work, **When** the reviewer asks for changes with a comment, **Then** the suggester is notified, edits the same suggestion and sends it again.
6. **Given** any decision, **Then** the suggester is notified, with the reason if it was declined.
7. **Given** an accepted suggestion whose draft is not yet public, **When** its suggester opens the draft, **Then** they can correct the statement and tests, but cannot publish it. **When** it has been published, **Then** they can no longer edit it.
8. **Given** a problem with a mistake, **When** a reviewer opens the suggestion, **Then** they see how to contact the suggester.

---

### User Story 3 - See everything that waits, in one place (Priority: P1)

An administrator opens the dashboard and sees at once what needs a decision, how long the oldest item has waited, and whether submissions and active users are rising or falling. One step leads to each item, and shortcuts start the common tasks.

**Why this priority**: Requests are only useful if somebody notices them. The overview already helps with tickets, cheating reports and clarifications.

**Independent Test**: Create one waiting item of each kind and compare the overview with the pages it links to.

**Acceptance Scenarios**:

1. **Given** open tickets, undecided cheating reports, unanswered clarifications, and waiting suggestions and organization requests, **When** an administrator opens the dashboard, **Then** each kind has its count, its oldest items and a link.
2. **Given** an unanswered clarification in a rated contest that is not private to an organization, **Then** it is shown. **Given** one in an unrated or an organization's contest, **Then** it is not.
3. **Given** a rated contest that ended yesterday without a plagiarism check, **Then** a reminder links to it. **When** a check has been run, **Then** the reminder is gone.
4. **Given** 1,200 submissions in the last 7 days and 1,000 in the 7 days before, **Then** the trend says that submissions rose by 20%.
5. **Given** a staff member who may handle tickets only, **When** they open the dashboard, **Then** they see tickets and nothing about the other kinds, not even a count.
6. **Given** nothing is waiting, **Then** the dashboard says so in one line instead of showing empty boxes.

---

### User Story 4 - Suggest a whole exam (Priority: P2)

A user has the paper of a recent provincial exam. They enter its name, date and category, add the PDF, and list the problems with their points. Tests come as one archive for all, one per problem, or as Polygon packages.

**Why this priority**: It feeds the exam library, but builds on the parts made for problems.

**Independent Test**: Suggest an exam of three problems with one PDF and one archive of tests, accept it, and check the draft exam and its three draft problems.

**Acceptance Scenarios**:

1. **Given** an eligible user, **When** they enter name, date, category, the PDF of the paper and at least one problem with name and points, **Then** they can send it.
2. **Given** a category that does not exist yet, **When** the user types its name, **Then** the suggestion keeps it. The category is created only if a reviewer confirms it, and the reviewer can choose an existing one instead.
3. **Given** one archive with a folder of tests for each problem, **When** it is uploaded, **Then** the user sees which tests go to which problem and can correct it.
4. **Given** a problem of the exam that is already on the site, **When** the user links it, **Then** accepting the exam uses that problem and makes no copy.
5. **Given** an accepted exam suggestion, **Then** a draft exam exists with its date, category, problems, order and points, together with a hidden draft for each new problem, and nothing is public yet.

---

### User Story 5 - Move between the two forms (Priority: P2)

Whichever button the user pressed, they arrive on the same page, with the right form open, and can switch to the other in one step.

**Why this priority**: Small, but asked for, and it keeps the entry points simple.

**Independent Test**: Open the page from both buttons, type in each form and switch back and forth.

**Acceptance Scenarios**:

1. **Given** the button to suggest an exam, **When** it is pressed, **Then** the shared page opens with the exam form.
2. **Given** text typed in one form, **When** the user switches to the other and back, **Then** the text is still there.
3. **Given** a half-written suggestion, **When** the page is closed and opened again on the same device, **Then** the typed text is offered again.

---

### User Story 6 - Request an organization (Priority: P2)

A teacher wants a space for a class. They choose a logo, an address, a name, a description and the purpose, add a photo that shows they are a teacher, and send the request. Once it is accepted the organization exists and they administer it.

**Why this priority**: It opens organizations to teachers, but fewer people need it than suggestions.

**Independent Test**: As an unrated user, send a request with proof, accept it, and check the organization and its administrator.

**Acceptance Scenarios**:

1. **Given** a blue user, **When** they fill in the request, **Then** no proof is asked for.
2. **Given** a user below blue, **When** they open the request form, **Then** they can qualify by adding a photo as proof of being a teacher, and cannot send without it.
3. **Given** a logo is wanted, **When** the user chooses one, **Then** they can upload an image, or pick an emoji or an icon from a set that the site itself provides. Without a choice the organization gets the default logo.
4. **Given** an address that is taken or malformed, **Then** the form says so before sending.
5. **Given** an accepted request, **Then** the organization exists with the requested details, the requester is its administrator, and they are notified.
6. **Given** a proof photo, **When** anyone but the requester or a reviewer tries to open it, **Then** they cannot.
7. **Given** an administrator on the public list of organizations, **Then** the direct "create organization" button is no longer there; it is in the admin dashboard.

---

### User Story 7 - Entry points that inform but do not disturb (Priority: P2)

Every visitor can discover that the site takes suggestions. Those who do not qualify see the buttons dimmed and learn what is required. Someone solving a problem never meets them.

**Why this priority**: It makes the features known and gives users a goal, without harming the main use of the site.

**Independent Test**: Visit the listed pages as a guest, an unrated user, a cyan and a blue user, on a computer and on a phone.

**Acceptance Scenarios**:

1. **Given** a user below cyan, **When** they point at, focus or tap the dimmed button, **Then** they read the requirement and how far they are from it.
2. **Given** any user on the page of a problem, contest, mock exam or submission, **Then** no suggestion button is shown.
3. **Given** a guest, **When** they press a button, **Then** they are asked to sign in and told the requirement.

---

### User Story 8 - Reviewers hear of new work outside the site (Priority: P2)

When something new waits, the people who can handle it get a notification on the site, and the team's mailbox and Discord channel get a short message with a link.

**Why this priority**: Administrators are not always on the site, but the overview already covers the need while they are.

**Independent Test**: Create one item of each kind and check the notifications, mailbox and Discord channel against FR-034.

**Acceptance Scenarios**:

1. **Given** a new suggestion, **Then** every reviewer of that kind has a notification linking to it, and one mail and one Discord message are sent.
2. **Given** a new contest clarification, **Then** only its existing rules apply: the organizers' notification and the mail, and no Discord message.
3. **Given** a user who sends ten suggestions in a row, **Then** the mailbox and channel get a summary, not ten messages.
4. **Given** the mail server or Discord is down, **Then** sending the suggestion still succeeds.

---

### User Story 9 - Overview for organization admins (Priority: P3)

An organization's administrator sees whether their members are active, and which questions in the organization's contests need an answer.

**Why this priority**: Valuable to teachers, but separate from the suggestion flow.

**Independent Test**: As the administrator of one of two organizations, compare the overview with that organization's members and contests.

**Acceptance Scenarios**:

1. **Given** an organization administrator, **When** they open its overview, **Then** they see the submission and active member trends of that organization, and unanswered clarifications of its contests.
2. **Given** an administrator of another organization, or an ordinary member, **When** they try to open it, **Then** they are refused.
3. **Given** permission to create problems or contests in the organization, **Then** shortcuts for them are shown.

---

### Edge Cases

- **Rating falls below cyan** (for example by decay) after sending: suggestions already sent stay valid and can still be edited and resent.
- **Suggester is restricted, banned or deleted**: a restricted user cannot send; waiting items remain for review, and a deleted user is shown as such.
- **PDF too large**: the form says so before uploading and offers the link field. A link that later stops working is something the reviewer can send back for changes.
- **Broken PDF, broken or hostile archive**: refused with a reason, without affecting other users. A PDF that looks whole but cannot be read, for example because of a password, is accepted, and the reviewer is told.
- **Upload interrupted** on a slow connection: it can be retried without starting the form again.
- **Accepting fails halfway**, for example at the third problem of an exam: nothing is left behind and the suggestion still waits.
- **Address of an organization taken** between request and acceptance: the reviewer must choose another before accepting.
- **Requester already administers the most organizations allowed**: the button is dimmed with that reason.
- **Trend with nothing in the earlier period**: shown as "new", not as an infinite rise.
- **Same material twice**: the user is warned about their own identical file; reviewers see possible duplicates by name.
- **During a strict contest or running mock exam**: the existing rules on what may be opened apply to the suggestion pages.
- **A link from a suggestion**: shown as a plain external address; the site never fetches it by itself.

## Requirements *(mandatory)*

### Functional Requirements

**Who may suggest, and where**

- **FR-001**: Users who have taken part in at least one rated contest and whose current rating is 1400 or more MUST be able to suggest problems and exams. Holders of today's permission to suggest problems MUST keep that right for both.
- **FR-002**: Users whose current rating is 1600 or more, or who attach proof of being a teacher, MUST be able to request an organization.
- **FR-003**: The entry points MUST be visible to everyone, guests included. Where the viewer does not qualify they MUST be dimmed and explain the requirement on hover, on keyboard focus and on tap. The organization button is dimmed for a user below blue, but its explanation MUST link to the way with a teacher's proof.
- **FR-004**: Entry points MUST be secondary in appearance and placed only on: the list of problems, below its other side content; the exam library; and the list of organizations. They MUST NOT appear on the page of a problem, contest, mock exam or submission, or open by themselves anywhere.
- **FR-005**: Eligibility MUST be checked when something is sent, not only where the button is shown.

**The shared suggestion page**

- **FR-006**: Problem and exam suggestions MUST share one page with an address for each form, a one-step switch, and a list of the user's own suggestions with their states. The existing address for suggesting problems MUST keep working.
- **FR-007**: Switching forms, a failed save and an accidental reload MUST NOT lose typed text. Files need to be chosen again only after a reload.
- **FR-008**: Optional fields MUST be grouped and closed at first, so that the required ones fit on one screen of a computer. The page MUST have a guide with a statement template, an example archive and what reviewers look for.

**Problem suggestions**

- **FR-009**: A problem suggestion MUST need only a name and a statement, besides the contact that is already filled in (FR-054). The statement is a PDF, a link to one (FR-041), or Markdown, written in the form or uploaded, following the template or free.
- **FR-054**: Problem and exam suggestions MUST carry at least one way to contact the suggester: mail, Discord, Facebook, Zalo or another they name. The form MUST start with the mail address of the account, and later with what was used last, so that nothing needs to be typed. Contact details MUST be visible only to the suggester and to reviewers.
- **FR-010**: It MUST accept these optional parts: a test archive, problem types, a written solution, and sample code with its language.
- **FR-011**: Alternatively, a full Polygon package for Linux MUST be enough by itself.
- **FR-012**: A test archive in an unknown layout MUST be accepted. The user MUST be told what was recognised, without being required to correct it.

**Exam suggestions**

- **FR-013**: An exam suggestion MUST need a name, a date, the PDF of the whole paper or a link to it, a category, and at least one problem with name and points. The category is an existing one or a new name.
- **FR-014**: Each problem of an exam MUST accept the optional parts of FR-010, a statement of its own, and a Polygon package, or be a link to a problem on the site that the suggester may see.
- **FR-015**: Tests MUST be accepted as one archive for all problems or one per problem. For one archive the site MUST propose which part belongs to which problem, and let the user correct it.

**Review**

- **FR-016**: Seeing all suggestions and deciding on them MUST need one new permission, "manage suggestions", for problems and exams alike. Superusers hold it. Deciding on organization requests MUST need the existing permission to create organizations. Requests that do not ask for own problems are accepted without a decision, see FR-016 of spec 009.
- **FR-017**: A suggestion MUST be in one of these states: waiting, changes requested, accepted, declined, withdrawn. Its author may edit or withdraw it while it waits or changes are requested.
- **FR-018**: Reviewers MUST be able to read the statement in place, download every file, and accept, ask for changes with a comment, decline with a reason, or mark as spam.
- **FR-019**: Accepting a problem suggestion MUST create a hidden draft problem filled from its material: name, statement, types, tests, solution, sample code and, from a Polygon package, limits and checker. The reviewer MUST confirm or change the proposed code first. Missing points and limits get the site's defaults, clearly marked for checking.
- **FR-020**: Accepting an exam suggestion MUST create a draft exam and a hidden draft for each new problem, in order and with points. A problem without its own statement MUST show the paper's PDF, limited to the pages the reviewer chooses, if any.
- **FR-021**: The solution and sample code MUST NOT become visible to the public by accepting; they stay drafts for the reviewer.
- **FR-022**: Whatever could not be read automatically MUST be listed for the reviewer, and MUST NOT block accepting. Accepting MUST happen completely or not at all, and at most once.
- **FR-023**: Accepting MUST NOT publish anything. Publishing keeps its own permissions and pages. The suggester MUST be recorded on the problem, so that contribution points work as today.
- **FR-055**: Until it is published, the suggester MUST be able to see and edit the draft made from their suggestion: a problem with its statement and tests, or an exam with its new problems. This holds without any special permission and after their rating drops. It MUST NOT include publishing, deleting, or any right on existing problems that the exam links to. It ends when the draft is published, unless a reviewer makes them an author, and pauses while a contest uses the problem. It MUST NOT open other people's submissions or tickets.
- **FR-024**: Suggestions and their files MUST be visible only to their author and to reviewers, and MUST NOT appear in any public list, search, count or feed. For everyone else they do not exist.
- **FR-025**: Hidden problems suggested the old way MUST remain reachable for reviewers in the same queue. Suggesters, including holders of today's permission to suggest, MUST see and manage only what they suggested themselves, not each other's as today. This covers lists, addresses opened directly, files, and the drafts of FR-055.

**Organization requests**

- **FR-026**: A request MUST contain an address (slug), a name, a description of at least 50 characters and a purpose of at least 30. A logo is optional: an uploaded image, an emoji, or an icon from an openly licensed set served by the site itself.
- **FR-027**: The address MUST be checked for form and availability while typing, and again when accepting.
- **FR-028**: Accepting MUST create the organization with the requester as its administrator. Other settings follow today's defaults: unlisted and closed until its administrator changes that. The existing limit on how many organizations one person may administer MUST apply. What the organization may create is in FR-018 to FR-021 of spec 009.
- **FR-029**: Proof photos MUST be visible only to the requester and to reviewers, MUST NOT be sent by mail or to Discord, and MUST be deleted 30 days after the decision. The form MUST say so and advise covering details that are not needed.
- **FR-030**: Direct creation of an organization MUST remain for those with the permission, but only from the admin area. The button MUST be removed from the public pages, and its old address MUST lead to the right place for the viewer.

**Notices**

- **FR-031**: Each new or resent suggestion and request MUST notify all of its reviewers on the site, with a link. Each decision MUST notify the author.
- **FR-032**: Mail MUST go to one configured mailbox, by default claoj.edu.vn@gmail.com, and Discord messages to the channel that tickets use today.
- **FR-033**: Messages outside the site MUST hold only the kind, title, sender and link; never statements, tests, solutions, proof, contact details or the evidence of a cheating report.
- **FR-034**: Notices outside the site MUST follow this table:

  | What waits | On the site | Mail | Discord |
  |---|---|---|---|
  | Ticket | as today | new | as today |
  | Cheating report | overview | new | new |
  | Contest without a plagiarism check | overview | none | none |
  | Problem or exam suggestion | reviewers | new | new |
  | Organization request | reviewers | new | new |
  | Contest clarification | as today | as today | none |

- **FR-035**: Items of one kind that follow each other within 10 minutes MUST be combined: the first is sent at once, the rest as one summary. Tickets on Discord stay as they are.
- **FR-036**: A failed notice MUST NOT fail or delay the user's action, and MUST be recorded for administrators.

**Spam protection and sizes**

- **FR-037**: The main limit MUST be on what is *waiting*, not on how much a person contributes over time:

  | Suggester | Suggestions that may wait at once |
  |---|---|
  | None accepted yet | 5 |
  | 1 to 4 accepted | 20 |
  | 5 or more accepted, or holder of today's permission | 100 |

  An exam counts as one, whatever its number of problems. Suggestions with changes requested do not count.
- **FR-038**: Besides, one person MUST NOT send more than 30 suggestions in 24 hours. A person may have one waiting organization request, may ask again 7 days after one was declined, and MUST NOT send more than 3 in 24 hours.
- **FR-039**: Declining MUST NOT count against a suggester. Only "spam" does: the second within 90 days stops the person from sending for 30 days. Reviewers MUST be able to undo both.
- **FR-040**: A person who reaches a limit MUST be told which one and when they can go on, and MUST keep what they typed. No captcha or approval step is added before sending. An identical file sent by the same person while the first still waits MUST be refused, with a link to the first.
- **FR-041**: A PDF MUST be at most 20 MB. For a larger one the form MUST ask for a link from Google Drive, OneDrive, Dropbox or another cloud drive, and remind the user to open it to anyone with the link. Links MUST be secure web addresses.
- **FR-042**: Other limits MUST be: 5 MB for a proof photo, 2 MB for a logo, 100 KB for a Markdown statement (what the site stores), 256 MB for a test archive or package, and 1 GB for all files of one person's undecided suggestions. A link may replace archives and packages too. Limits MUST be shown beside the field and checked before uploading and again on arrival.
- **FR-043**: Files MUST be checked by content, not by name. Archives MUST be protected against excessive unpacked size, and unsafe paths. Nothing sent by a user may run or be shown as an active page on the site.
- **FR-044**: Files of declined suggestions MUST be deleted after 90 days and those of withdrawn ones within about a day; the text and the decision remain.

**Admin overview**

- **FR-045**: The dashboard MUST begin with what is waiting: open tickets, undecided cheating reports, unanswered clarifications, problem suggestions, exam suggestions and organization requests, each with a count, the oldest items with their age, and a link to handle them.
- **FR-056**: Beside the cheating reports, the dashboard MUST remind those who may run plagiarism checks of rated contests that ended within the last 30 days and have had none, with a link to start one. The reminder goes away once a check has been run. Results of checks are not counted as waiting.
- **FR-046**: Clarifications MUST be those of contests that are rated and not private to an organization, and that have not ended. Questions about a contest that has ended are not counted.
- **FR-047**: It MUST show submissions and active users for the last 7 days against the 7 days before, with number, direction and percentage, and offer 30 days. An active user is one who submitted at least once in the period. Direction MUST NOT be shown by colour alone.
- **FR-048**: Everyone MUST see only the kinds they may handle; the server MUST leave out the others. Site-wide trends are for those who may see site statistics today.
- **FR-049**: Shortcuts MUST start a problem, contest, exam, organization and blog post, and a Polygon import, each only for those who may do it.
- **FR-050**: What the dashboard shows today (totals, recent submissions, judges, recent changes) MUST remain, below the new parts. If one part fails to load, the others MUST still show.
- **FR-051**: Administrators of an organization MUST have an overview of that organization only: trends of submissions by its members and of active members, unanswered clarifications of its contests that have not ended, and shortcuts for what they may create there.

**General**

- **FR-052**: Everything MUST work on a phone and by keyboard, in Vietnamese and English, in light and dark, with clear loading, empty and failed states.
- **FR-053**: Every decision MUST be recorded with who made it and when.

### Key Entities

- **Problem suggestion**: author, contact details, name, statement (text, file or link), optional tests, types, solution and code, or a package; state, review comments, and the problem made from it.
- **Exam suggestion**: author, contact details, name, date, category (existing or proposed), paper, an ordered list of problems with points; state, comments, and the exam made from it.
- **Exam suggestion problem**: name, points and the optional parts of a problem suggestion, or a link to an existing problem.
- **Organization request**: requester, logo choice, address, name, description, purpose, proof if needed; state, reason, and the organization made from it. Not to be confused with today's requests to *join* an organization.
- **Attached file**: owner, kind, size, and when it is to be deleted.
- **Suggester standing**: number accepted, spam marks, and until when sending is stopped.
- **Waiting item**: what the overview shows of any kind: title, sender, age, link. It is worked out from the items above and from tickets, cheating reports and clarifications, not stored separately.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An eligible user with a PDF at hand sends a problem suggestion in under 2 minutes; an exam of five problems with one archive in under 8.
- **SC-002**: At least 80% of first-time suggesters in a trial send a usable suggestion without help.
- **SC-003**: For a suggestion with a readable statement and tests, a reviewer reaches a filled draft in under 1 minute, without copying anything by hand.
- **SC-004**: 95% of new items reach the mailbox and Discord within 2 minutes, or within 12 when combined.
- **SC-005**: An administrator can tell from the first screen of the dashboard what waits and for how long, and opens any shown item in one step.
- **SC-006**: Counts and trends of the overview match the underlying pages and data in 100% of test cases, for each role.
- **SC-007**: In a check as a guest, an ordinary user, another suggester and an administrator of an organization, no suggestion, its files or any proof photo can be found or opened.
- **SC-008**: Pages of problems, contests, mock exams and submissions look the same and load as fast as before.
- **SC-009**: A trusted suggester can send 30 good suggestions in one day without being stopped, while a new account cannot leave more than 5 waiting.
- **SC-010**: 90% of suggestions get a first decision within 7 days in the first three months.

## Assumptions

What was found on 2026-12-29:

- Suggesting a problem needs a special permission and creates a hidden problem at once. Everyone with that permission sees all suggestions; opening it to many users without FR-024 and FR-025 would leak unpublished problems.
- The "exam suggestions" in the admin area are something else: groups of existing problems that the site proposes from their names. They stay, and need a name that cannot be confused with exams suggested by users.
- New tickets are sent to Discord but not by mail. Contest clarifications are sent by mail to claoj.edu.vn@gmail.com and notify the organizers.
- The "organization requests" in the admin area are requests to join, and read-only.
- PDF statements are already limited to 20 MB, one person may administer three organizations, and Polygon packages can already be imported by staff.

Chosen as defaults:

- The rule for clarifications in the overview is about the overview only: contests of organizations are left to their administrators (FR-051).
- Results of plagiarism checks have no waiting state and stay on their own page. A missing check (FR-056) is only a reminder, so it sends no mail or Discord message.
- Organization requests carry no contact field: the requester is reached through the account.
- A whole paper cannot be split into statements reliably, so the reviewer chooses pages (FR-020) instead of the site guessing.
- Teacher's proof is judged by a person; the site does not verify it.
- By sending, users confirm that they may share the material; the form says so in one line, without a further step.

Depends on:

- The exam library (`specs/005-exam-library`), the Polygon import, and the clarifications of `specs/007-strict-contests`.

Out of scope:

- Discussion threads between reviewer and suggester beyond the comments of each decision.
- Reading statements out of scanned PDFs, or generating tests or solutions.
- Voting on suggestions, or showing them to the public.
- Fetching files from cloud drives automatically.
- Changing contribution points, ratings, or how contests and mock exams work.

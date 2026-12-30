# Feature Specification: Organization Roles, Joining and Badges

**Feature Branch**: none created by this spec

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "Organizations, the avatar menu and the list of exams: (1) requests to join with a teacher's proof always need approval, a rejected person waits before asking again, organizations invite people; (2) an administrator is always a member, hands over before leaving, and the last one can only dissolve the organization; (3) deputy administrators and blog posting rights; (4) number badges for join requests, contest clarifications and decisions on suggestions; (5) a clearer avatar menu, organization list, management page and home page; (6) the list of exams shows and sorts by how many people really sat each exam. Tests for each role, migrations that lose nothing, and a UX review of the organization user stories."

Today an organization has administrators and members and nothing between. A rejected person can ask again at once, an administrator who presses "leave" is not told why nothing happens, an administrator need not be a member, and the avatar menu leads to a single organization at most.

**Terms**

- **Administrator**: administrator of an organization, not of the site. **Site staff** are the people who run CLAOJ.
- **Deputy**: a member with some of an administrator's rights (table in FR-020).
- **Contest** is "kỳ thi" on the Vietnamese site. **Exam** is an entry of the exam library, "đề thi". Section 6 of the request is about exams only.
- **Ignored request**: a request to join that was put aside without a decision. It is in a list of its own and in no badge.

## Clarifications

### Session 2026-12-30

- Q: Is the rule about a teacher's proof about joining an organization or creating one? → A: Creating. Who is below the required rating and sends a proof waits for site staff, also without asking for own problems. Who has the rating still gets the organization at once unless they ask for own problems. This changes the rule of spec 009 that every request without own problems is accepted by itself.
- Q: Are the problems and contests of a dissolved organization erased? → A: Yes, after 30 days in which they are hidden and site staff can restore the organization.
- Q: What does the badge for decisions on suggestions count? → A: Two things. "My suggestions" counts, for the person who suggested something to the site, the responses and decisions they have not seen. The decision on an organization's request to create own problems is counted under "My organizations", for its administrators.
- Q: Does a rejection come with a time during which the person cannot ask again? → A: No, this replaces the lock of the first request. Administrators and deputies get "ignore" besides: the request leaves the badges and moves to a separate list that both can open.
- Q: What does the sender of an ignored request see? → A: The same as before, that the request waits. They are not told that it was ignored.
- Q: May an organization create rated contests? → A: No.
- Q: What does the ratings page say about points lost by people rated 1900 or more? → A: Nothing while that rule is switched off.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An outsider asks to join (Priority: P1)

A person finds an organization, asks to join with a reason, and sees whether the request waits or was decided. Administrators and deputies can put a request aside without deciding.

**Why this priority**: It is how every member arrives, and unwanted requests cannot be put aside today.

**Independent Test**: As an outsider, ask to join a closed organization, be rejected, and ask again. As a deputy, ignore the second request, check the badge, and accept it from the list of ignored requests.

**Acceptance Scenarios**:

1. **Given** a closed organization, **When** an outsider sends a request, **Then** it waits until an administrator or deputy decides, whatever the person's rating.
2. **Given** a waiting request, **When** its sender opens the organization, **Then** they see that it waits and since when, and can withdraw it.
3. **Given** a rejection, **When** the person opens the organization or the notification, **Then** they see that it was rejected and can ask again at once, and the reviewer of the new request sees the earlier rejection.
4. **Given** a waiting request, **When** an administrator or deputy ignores it, **Then** it leaves the waiting list and every badge, and is in the list of ignored requests for all administrators and deputies.
5. **Given** an ignored request, **When** an administrator or deputy opens that list, **Then** they can accept it, reject it or move it back to the waiting ones.
6. **Given** an ignored request, **When** its sender opens the organization, **Then** they see that it waits, exactly as before.

---

### User Story 2 - Administrators run the organization and hand it over (Priority: P1)

An administrator decides on requests, appoints others, and can leave or close the organization without help from site staff.

**Why this priority**: Leaving fails without a reason today, and nobody can hand an organization over.

**Independent Test**: As the only administrator, press "leave", follow the way to appoint a member, and leave. In a second organization, dissolve it.

**Acceptance Scenarios**:

1. **Given** any member, **When** an administrator makes them an administrator and confirms, **Then** they are one, and are notified.
2. **Given** another administrator exists, **When** an administrator leaves, **Then** they lose both the role and the membership after one confirmation.
3. **Given** the last administrator, **When** they press "leave", **Then** they read why they cannot, with two ways on: appoint someone, or dissolve the organization.
4. **Given** the last administrator, **When** they choose to dissolve, **Then** they see how many problems, contests and members are affected and that everything is erased after 30 days, and can confirm only after typing the organization's name.
5. **Given** an organization dissolved less than 30 days ago, **When** site staff restore it, **Then** its problems, contests, posts, members and roles are as before. **Given** 30 days have passed, **Then** it is erased and cannot be restored.
6. **Given** two administrators who leave at the same moment, **Then** one of them is refused and the organization keeps an administrator.
7. **Given** an administrator from before this feature who was not a member, **When** it is released, **Then** they are a member, and nobody lost a role or membership.

---

### User Story 3 - A deputy helps (Priority: P1)

A teacher makes an assistant a deputy. The assistant handles members, contests and blog rights, and cannot take the organization over.

**Why this priority**: Without it, any help means giving away full control.

**Independent Test**: As a deputy, do each thing in the table of FR-020, on the pages and by direct requests, and compare the results with the table.

**Acceptance Scenarios**:

1. **Given** a deputy, **When** they open the management page, **Then** they see what they may do, and not controls that would refuse them.
2. **Given** a deputy, **When** they accept a request, remove an ordinary member, create a contest or change blog rights, **Then** it works as for an administrator.
3. **Given** a deputy, **When** they try to appoint anyone, change or remove an administrator or another deputy, or dissolve the organization, **Then** the server refuses.
4. **Given** a deputy who is demoted or leaves, **Then** their rights end at once.

---

### User Story 4 - A teacher new to the site gets an organization (Priority: P1)

A teacher who has never used CLAOJ registers, asks for an organization, and brings the class in.

**Why this priority**: Teachers are the reason organizations exist, and they give up early.

**Independent Test**: From a new account, request an organization with a proof, have site staff accept it, and invite one pupil, without instructions.

**Acceptance Scenarios**:

1. **Given** a new account without organizations, **When** the teacher opens "My organizations", **Then** the empty page explains organizations and offers to find or request one.
2. **Given** a teacher below the required rating, **When** they send a request with a proof, **Then** no organization exists yet, whether or not they asked for own problems, and they are told that site staff decide and where to follow it.
3. **Given** a teacher with the required rating who does not ask for own problems, **When** they send the request, **Then** the organization exists at once.
4. **Given** a new organization, **When** the teacher first opens it, **Then** inviting people and creating a contest are the visible next steps.

---

### User Story 5 - An organization invites people (Priority: P2)

An administrator or deputy invites a person by username. The person accepts or declines.

**Why this priority**: It saves pupils from finding the organization, but asking to join already works.

**Independent Test**: Invite three people; one accepts, one declines, one lets it expire.

**Acceptance Scenarios**:

1. **Given** an invitation, **When** the person opens the notification or the organization's page, **Then** they see who invited them and until when, with "accept" and "decline".
2. **Given** they accept, **Then** they are a member at once, without another decision.
3. **Given** they decline, **Then** they do not become a member, and the organization sees that they declined.
4. **Given** 30 days have passed, **When** they open the invitation, **Then** they read that it expired and can ask to join instead.
5. **Given** a waiting invitation, **When** the organization withdraws it, **Then** it can no longer be accepted.

---

### User Story 6 - See that something waits (Priority: P2)

Those responsible see a number on their avatar and on the tab where the work is, as in a phone app.

**Why this priority**: Requests stay unanswered because nobody looks, yet the pages work without badges.

**Independent Test**: Create one join request, one clarification, one answered suggestion and one decision on an organization's right to create problems, and compare the badges of an administrator, a deputy, a contest author, the suggester, a member and an outsider.

**Acceptance Scenarios**:

1. **Given** two waiting join requests, **When** an administrator or deputy opens any page, **Then** the avatar shows a badge, the menu entry shows 2, and so does the requests tab.
2. **Given** one of them is handled by someone else, **When** the page is next loaded or focused, **Then** the number is 1.
3. **Given** an unanswered clarification in an organization's contest, **Then** the contest's authors and curators and the organization's administrators see it counted, and can open and answer it.
4. **Given** a person who suggested a problem to the site, **When** a reviewer responds or decides, **Then** "My suggestions" shows 1 for them until they have seen it.
5. **Given** a decision on an organization's request to create own problems, **Then** "My organizations" shows it to each of the organization's administrators until that person has seen it, and not to deputies.
6. **Given** nothing waits, **Then** there is no badge, rather than a zero.

---

### User Story 7 - Find one's organizations and suggestions (Priority: P2)

Everyone finds "My organizations" and "My suggestions" in the avatar menu, and sees every organization they belong to with their role.

**Why this priority**: The wrong list hides organizations from the people who run them.

**Independent Test**: As a member of two organizations, administrator of a third and deputy of a fourth, open the menu and the list.

**Acceptance Scenarios**:

1. **Given** any signed-in person, **When** they open the menu, **Then** both entries are there, also when there is nothing behind them.
2. **Given** four organizations, one of them unlisted, **When** they open "My organizations", **Then** all four appear once, with "administrator" or "deputy" where it applies.
3. **Given** exactly one organization, **When** they use the entry, **Then** it still opens the list.

---

### User Story 8 - A member takes part (Priority: P2)

A member opens the organization and finds its contests, problems and news without searching.

**Why this priority**: This is the daily use; it works today, but news is on a separate page.

**Independent Test**: As a member, join a running contest, open a problem and read a post, each from the organization's home page.

**Acceptance Scenarios**:

1. **Given** a member, **When** they open the home page, **Then** running and coming contests, problems and the latest posts can be reached from it with one press.
2. **Given** all members may post, **When** a member who is not banned opens the home page, **Then** they can write a post. **Given** posting is off or they are banned, **Then** they cannot, and the page says why.
3. **Given** an outsider, **When** they open the home page, **Then** they see no post, private problem or private contest, but how to join.

---

### User Story 9 - An outsider tries to do damage (Priority: P1)

Someone floods an organization with requests, guesses addresses, or tries to gain a role.

**Why this priority**: Organizations hold unpublished problems and pupils' work.

**Independent Test**: As an outsider and as an ordinary member, call every action of this feature directly.

**Acceptance Scenarios**:

1. **Given** an outsider, **When** they call any management action, **Then** it is refused and nothing changes.
2. **Given** a person with a waiting or ignored request, **When** they send more requests, **Then** none is stored and nobody is notified again.
3. **Given** an outsider, **When** they ask for the lists of waiting or ignored requests, invitations or banned posters, **Then** they get nothing from them.
4. **Given** somebody else's invitation, **When** a person tries to accept it, **Then** it does not exist for them.

---

### User Story 10 - Choose an exam others have sat (Priority: P3)

A student sees how many people seriously sat each exam and sorts by it.

**Why this priority**: Useful and independent, but small.

**Independent Test**: Let one person sit an exam twice for long enough and another stop after a minute; the exam shows 1.

**Acceptance Scenarios**:

1. **Given** attempts of at least a quarter of the time, **When** a visitor opens the list of exams, **Then** each exam shows the number of different people who made one.
2. **Given** the list, **When** they sort by this number, **Then** the highest come first, exams with equal numbers keep the usual order, and filters stay in place.
3. **Given** the list of contests, **Then** nothing changed there.

---

### User Story 11 - Read rating rules that are in force (Priority: P3)

A visitor opens the ratings page and reads only rules that apply.

**Why this priority**: Small, but the page now threatens a loss that does not happen.

**Independent Test**: Switch the rule off and on, and open the ratings page each time as a guest.

**Acceptance Scenarios**:

1. **Given** the rule for skipped contests is off, **When** anyone opens the ratings page, **Then** nothing about losing points from 1900 is there.
2. **Given** it is on, **Then** the explanation is there.

### Edge Cases

**Joining and invitations**

- **Request and invitation at once**: whoever is invited while their request waits, or asks while invited, has said yes on both sides. They become a member, and both are closed.
- **Invited while their request is ignored**: treated like a waiting request, so they become a member.
- **Two people decide on the same request**: the first decision stands; the second person is told what was decided.
- **Member limit reached**: neither a request nor an invitation can be accepted. The person is told that the organization is full, and the invitation stays valid until its date.
- **Organization opens while requests wait or are ignored**: their senders can join directly, which closes the request.
- **Ignored request withdrawn and sent again**: the new one goes to the ignored list too, without a notice or badge. A rejection or acceptance ends this.
- **Inviting** a member, a person with a waiting invitation, or an unknown username is refused with that reason, without affecting others invited in the same step.
- **Invited to an unlisted organization**: the invited person can open its page.
- **Removed members** may ask again.

**Roles**

- **Administrator removed from the members by site staff**: they stop being an administrator too, unless they are the last one, which is refused.
- **Last administrator deletes their account**: they must hand over or dissolve first, with the same explanation as for leaving.
- **Last administrator is banned by site staff**: the organization stays; site staff appoint another.
- **Appointed person already is a deputy**: they become an administrator and are no longer a deputy.
- **Organization renamed while the dissolve dialog is open**: the name at the time of confirming counts.
- **Links to a dissolved organization**, its problems or contests answer as if they did not exist, also during the 30 days. Its name and address stay taken until it is erased.
- **Contest of the organization is running when it is dissolved**: the dialog says so; the contest ends for everyone.
- **Organization without any administrator from before**: it stays as it is and is listed for site staff in the release notes.
- **Banned from posting, then made deputy or administrator**: the ban ends.

**Badges and exams**

- **Several responses to one suggestion**: each unseen one counts, and opening the suggestion marks all of them as seen.
- **More than 99** is shown as "99+".
- **Clarification of a contest that has ended** is not counted, as in the overview today.
- **Exams of several days**: one day sat for a quarter of that day's time is enough; a person counts once for the exam.
- **Attempt still running**: it counts once a quarter of its time has passed.

## Requirements *(mandatory)*

### Functional Requirements

**Joining**

- **FR-001**: Every request to join a closed organization MUST wait for an administrator or deputy. No rating or other property of the person MUST lead to acceptance by itself. Requests to join carry no proof.
- **FR-002**: Administrators and deputies MUST be able to accept, reject or ignore a waiting request. A rejected person MUST be able to ask again at once.
- **FR-003**: Ignoring MUST take the request out of the waiting list and all badges, without deciding on it. Later requests of the same person to the organization MUST be ignored too until one is accepted, rejected or moved back. The sender MUST go on seeing the request as waiting, with its date and the way to withdraw it, and nothing sent to them, on the page or by the server, MUST tell that it was ignored.
- **FR-004**: Administrators and deputies MUST have a separate list of ignored requests, with sender, reason, date and who ignored them, and be able to accept, reject or move back each one. The list MUST NOT carry a badge.
- **FR-005**: A person MUST be able to withdraw a request that is not decided.
- **FR-006**: The person MUST be notified when a request is accepted or rejected.

**Requesting a new organization**

- **FR-037**: A request to create an organization by a person below the required rating, who therefore sends a teacher's proof, MUST wait for site staff in every case. Site staff MUST see the proof while deciding.
- **FR-038**: A person with the required rating MUST still get the organization at once under the rules of spec 009. The form MUST say before sending which of the two applies. Organizations that exist already MUST NOT be affected.

**Invitations**

- **FR-007**: Administrators and deputies MUST be able to invite one or several people by username, see all invitations with their state, and withdraw waiting ones.
- **FR-008**: An invitation MUST expire 30 days after it was sent. Accepting it MUST make the person a member without a further decision.
- **FR-009**: The invited person MUST find "accept" and "decline" both in the notification and on the organization's page.
- **FR-010**: Per organization and person there MUST be at most one waiting invitation, and after a refusal a new one only 30 days later. An organization MUST NOT send more than 200 invitations in 24 hours.

**Administrators**

- **FR-011**: Every administrator and deputy MUST be a member, at all times and however the role was given, including by site staff.
- **FR-012**: At release, administrators who are not members MUST be added as members, even beyond a member limit. No role, membership or other data MUST be lost, and running this step twice MUST change nothing more.
- **FR-013**: Administrators MUST be able to make any member an administrator or deputy, and to take either role away.
- **FR-014**: No action, also not two at the same moment, MUST leave an organization that has an administrator without one, except dissolving it.
- **FR-015**: An administrator MUST be able to leave while another remains. For the last one, "leave" MUST explain the reason and lead to appointing someone or dissolving.
- **FR-016**: Only the last remaining administrator MUST be able to dissolve an organization. The dialog MUST name the numbers of problems, contests and members affected, warn that all problems and contests of the organization are lost, say that they are erased after 30 days, and need the organization's exact name.
- **FR-017**: After dissolving, the organization, its problems, contests and posts MUST at once be out of reach for everyone but site staff, and former members MUST be notified. For 30 days site staff MUST be able to restore all of it. After that it MUST be erased, with the submissions to its problems, and what is counted from them MUST be worked out anew.
- **FR-018**: Problems and contests that also belong to another organization, and public problems that the organization's contests used, MUST NOT be affected by dissolving or erasing. A rated contest MUST NOT be erased, as people's ratings rest on it; it stays hidden.
- **FR-019**: Changes of roles, removals, rejections, ignored requests, dissolving, restoring and erasing MUST be recorded with who did it and when, readable by site staff.

**Deputies**

- **FR-020**: Rights inside an organization MUST be as follows, checked by the server. An organization may have any number of deputies.

  | Action | Administrator | Deputy | Member | Outsider |
  |--------|---------------|--------|--------|----------|
  | Accept, reject or ignore requests, see ignored ones, invite | yes | yes | no | no |
  | Remove ordinary members | yes | yes | no | no |
  | Create contests and edit their own | yes | yes | no | no |
  | Change who may post in the blog | yes | yes | no | no |
  | Remove or edit posts of others | yes | yes | no | no |
  | Appoint and demote deputies and administrators | yes | no | no | no |
  | Edit the organization's settings | yes | no | no | no |
  | Create problems, where the organization has the right | yes | no | no | no |
  | Dissolve | last one only | no | no | no |
  | Write posts | yes | yes | if allowed | no |
  | See private contests, problems and posts | yes | yes | yes | no |

- **FR-021**: Administrators and deputies MUST be able to choose whether all members may post, and keep a list of members who may not. When it is off, only they post. It MUST be off for organizations that exist at release and for new ones.
- **FR-022**: Members' posts MUST be visible only to those who can see the organization's posts today, and never appear in the site's own news.

**Contests of an organization**

- **FR-039**: A contest created in an organization MUST NOT be rated, and nobody MUST be able to make it rated by a right they have in the organization. This holds on the server, also for administrators who may create rated contests elsewhere, and for copies of a contest. The form in an organization MUST NOT offer rating.
- **FR-040**: Contests that are rated already MUST keep their ratings.

**Badges**

- **FR-023**: Badges MUST show the number of items that wait or are unseen, on the avatar as a sum, on the menu entry, and on the tab where they are handled:

  | Item | Who sees it | Leaves the count when |
  |------|-------------|-----------------------|
  | Request to join | administrators and deputies | it is decided, ignored or withdrawn |
  | Unanswered clarification | authors and curators of the contest; for an organization's contest also its administrators | it is answered or deleted, or the contest ends |
  | Response to or decision on a suggestion to the site | the person who suggested it, on "My suggestions" | that person has seen it |
  | Decision on the organization's request to create own problems | administrators of the organization, on "My organizations" | that administrator has seen it |

- **FR-024**: Each response and decision counted under "My suggestions" MUST also be a notification, and seeing it in either place MUST mark it as seen in both. Nobody else, organization administrators included, MUST see a badge for another person's suggestions.
- **FR-025**: One item MUST count once per person, also for someone who is both author and administrator. Numbers MUST be right after a page load and after returning to the page, and have a text for screen readers.
- **FR-026**: Administrators of an organization MUST be able to answer the clarifications of its contests that they see counted, also when they are not authors.

**Pages**

- **FR-027**: The avatar menu MUST always show "My organizations" and "My suggestions" to signed-in people. Both MUST have an empty state that says what they are for and offers the next step.
- **FR-028**: "My organizations" MUST list every organization the person belongs to or runs, each once, unlisted ones included, with a mark for administrator or deputy. Unlisted ones MUST stay invisible to others.
- **FR-029**: The overview of an organization MUST become part of its management page, for administrators and deputies. The old address MUST lead there.
- **FR-030**: Posts MUST be a section of the organization's home page, with a way to all posts. Addresses of the blog and of posts MUST keep working.
- **FR-031**: Where an organization lacks the right to create problems, the button MUST be shown disabled to administrators. The explanation MUST appear only on hover, long press or keyboard focus, and its link to ask for the right MUST be usable in all three cases.
- **FR-032**: Each refusal in this feature MUST say why and what the person can do next, in Vietnamese and English, on phones and desktop.

**Exams**

- **FR-033**: The list of exams MUST show, for each exam, the number of different people with an attempt that lasted at least a quarter of its set time.
- **FR-034**: Visitors MUST be able to sort the list by that number. The usual order stays the default. Contests MUST NOT change.

**Ratings page**

- **FR-041**: While the rule that takes points from people rated 1900 or more for skipped contests is off, the ratings page MUST NOT mention it, in either language. While it is on, the text MUST be shown. If the state cannot be read, the text MUST be left out. The explanation beside the switch in the admin area stays.

**Acceptance of the whole**

- **FR-035**: Tests MUST cover each row of FR-020 for administrator, deputy, member and outsider, and each user story above MUST be walked through in a browser, on a phone width too, with the number of steps and the problems found written down.
- **FR-036**: The description of the pull request MUST go through sections 1 to 6 of the request, one by one.

### Key Entities

- **Role in an organization**: person, organization, administrator or deputy; exists only with a membership.
- **Request to join**: as today, plus who decided and when, "withdrawn" as a state, and whether, when and by whom it was ignored.
- **Invitation**: organization, person, who invited, sent, expires, state (waiting, accepted, declined, withdrawn, expired).
- **Blog rights**: per organization, whether all members may post, and the members who may not.
- **Record of actions**: organization, who, what, about whom, when.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a check of every action in FR-020 with all four roles, on the pages and by direct requests, 100% of the results match the table.
- **SC-002**: After release, every administrator is a member, and the numbers of administrators, members, requests, problems and contests are otherwise the same as before.
- **SC-003**: An ignored request is in no badge and can be found by every administrator and deputy in at most 2 presses from the management page.
- **SC-004**: An administrator with a waiting request reaches the decision from any page in at most 3 presses, and an invited person accepts in at most 2 from the notification.
- **SC-005**: A teacher with a new account sends a request for an organization in under 5 minutes, without help, and no organization is created on a proof that nobody looked at.
- **SC-006**: An administrator who wants to leave learns in one press what to do, and no organization is left without an administrator.
- **SC-007**: A person with several organizations finds all of them, with their roles, in at most 2 presses from any page.
- **SC-008**: Badges agree with the lists behind them in every case tested, and no badge appears for a person who cannot act on it.
- **SC-009**: For a test set of attempts, including repeated, short and running ones, the number shown for each exam equals the number counted by hand.

## Assumptions

**Rules the request leaves open**

- Joining an open organization stays immediate; FR-001 is about closed ones.
- "Tạo kỳ thi" for deputies means contests of the organization, under the rules for organizations' contests in spec 009: private, never rated. Exams stay with their editors.
- Deputies may invite, as they may already accept. Ignoring is for both, as the request says.
- Deputies cannot remove other deputies, since that would demote them.
- An administrator may demote another administrator, as the request forbids it only to deputies. The person is notified, and site staff can undo it.
- Someone made administrator by others is not refused by the limit of three organizations per person, which stays a limit on requesting new ones.
- Site staff keep the rights they have today in every organization.

**How things work today**

- "My organizations" shows one organization because the menu entry appears only for administrators and opens the organization directly when there is just one.
- Organizations' posts are for members, and only administrators with a permission of the site can write them. FR-021 replaces that permission.
- Site staff can only hide an organization today; its problems and contests stay. That action stays as it is.
- Erasing removes members' submissions to the organization's problems, and points earned with them. This follows from the decision to erase, and the dialog says it.
- A teacher's proof and a required rating exist only in requests to create an organization, and most of those are accepted without anyone seeing the proof.
- The time of an attempt runs on when the browser is closed, so an exam that is started and abandoned counts as sat unless the student ends it early.

**Out of scope**

- Keeping a removed member from joining an open organization again.
- Groups or classes inside an organization, invitations by mail or link, and roles that can be put together freely.
- Showing the number of people for contests.

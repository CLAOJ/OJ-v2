# Feature Specification: Waiting Invitations and a Page for One's Own Suggestions

**Feature Branch**: none created by this spec; it continues `specs/010-organization-roles`

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "Add the section of waiting invitations as designed: at the top of 'My organizations', with both answers, and counted on the avatar. An organization that is being reviewed is shown under 'My suggestions' on the page for suggesting, which does not fit: move it to the organizations page, into the same area as the waiting invitations. Also find a better place for the list 'My suggestions': someone who only wants to know how their suggestions are doing should not have to look at the form for making one." Added in clarification: requests to join in the same area, and numbers beside the lists of requests in the management of an organization.

Today an invited person learns of the invitation from the notification bell only; once that is marked as read, nothing reminds them. The list "My suggestions" is at the bottom of the page with the form, below a guide and a long form, and mixes requests about organizations with suggested problems and exams.

**Terms**

- **My organizations**: the section with the viewer's own organizations on the organizations page, where the avatar menu leads.
- **Organization request**: a request to site staff to create an organization, or to let an organization create its own problems.
- **Request to join**: a person's request to become a member of an existing organization. Administrators and deputies decide on it.
- **Suggestion**: a problem or an exam suggested to the site. From here on the word does not cover organization requests.
- **Open request**: one that waits for a reviewer, or that a reviewer sent back for changes.

## Clarifications

### Session 2026-12-30

- Q: Are requests to join that the viewer sent shown in the waiting area too? → A: Yes, with the invitations and the organization requests.
- Q: Does this work continue pull request 9? → A: Yes.
- Q: What is shown beside "Waiting", "Ignored" and the other lists of requests in the management of an organization? → A: The number of requests in each list.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An invited person finds the invitation (Priority: P1)

Someone was invited to an organization and missed or dismissed the notification. The avatar shows a number, the menu entry "My organizations" shows it too, and the invitation is the first thing there, with both answers beside it.

**Why this priority**: An invitation that is overlooked expires after 30 days, and the organization has to ask again without knowing why.

**Independent Test**: Invite a person, mark all their notifications as read, and have them find and accept the invitation starting from any page.

**Acceptance Scenarios**:

1. **Given** a waiting invitation whose notification was read, **When** the person looks at the avatar and its menu, **Then** the avatar and "My organizations" count it.
2. **Given** a waiting invitation, **When** the person opens "My organizations", **Then** they see above their organizations its name, who invited them, until when it is valid, and the buttons to accept and to decline.
3. **Given** that section, **When** the person accepts, **Then** without a reload the invitation is gone, the organization is in their list and the count is lower by one.
4. **Given** that section, **When** the person declines, **Then** the invitation is gone and the count is lower by one, and the organization is not in their list.
5. **Given** an invitation that expired or was withdrawn, **When** the person opens the page, **Then** it is neither listed nor counted.
6. **Given** several invitations, **When** the person opens the section, **Then** each has its own answers and the one that expires first is on top.

---

### User Story 2 - A teacher follows the organization they asked for (Priority: P1)

A teacher asked for a new organization. They look for it where organizations are, and see that it is being reviewed, that something has to be changed, or that it was declined and why.

**Why this priority**: People look for their organization among organizations. Listed among suggested problems, it seems lost.

**Independent Test**: Ask for an organization, then follow it from "My organizations" through a request for changes to approval, and check at each step that "My suggestions" does not mention it.

**Acceptance Scenarios**:

1. **Given** a request that waits for site staff, **When** its sender opens "My organizations", **Then** the area with the waiting invitations lists it with name, state and date, and leads to its page.
2. **Given** a reviewer who asks for changes, **When** the sender opens "My organizations", **Then** the request is marked as needing their work, and "My organizations" counts it until they have seen the answer.
3. **Given** an accepted request, **When** the sender opens "My organizations", **Then** the organization is in their list, and the request is no longer among those that wait.
4. **Given** a declined request, **When** the sender opens "My organizations", **Then** they can find it with the reason, also after they have seen it.
5. **Given** any organization request, **When** its sender opens "My suggestions", **Then** it is neither listed nor counted there.
6. **Given** the page of an organization request, **When** the sender goes back, **Then** they arrive at "My organizations".

---

### User Story 3 - A person follows the organizations they asked to join (Priority: P2)

Someone asked to join one or more organizations. "My organizations" shows which of these requests still wait, so that they need not open each organization.

**Why this priority**: The state is on each organization's page already, but only for people who remember where they asked.

**Independent Test**: Ask to join two organizations, have one request ignored, and withdraw the other from the waiting area.

**Acceptance Scenarios**:

1. **Given** a waiting request to join, **When** its sender opens "My organizations", **Then** the waiting area lists it with the organization's name, that it waits and since when, and a way to withdraw it.
2. **Given** a request to join that was ignored, **When** its sender opens "My organizations", **Then** it looks exactly like one that waits.
3. **Given** a waiting request to join, **When** its sender withdraws it in the area and confirms, **Then** it is gone without a reload, and they can ask again.
4. **Given** a request to join that is accepted, **When** the sender opens "My organizations", **Then** the organization is in their list and the request is gone from the area.
5. **Given** a request to join that is rejected, **When** the sender opens "My organizations", **Then** it is gone from the area; the notification and the organization's page say that it was rejected.

---

### User Story 4 - A suggester checks on their suggestions (Priority: P1)

Someone suggested problems and exams and wants to know how they are doing. "My suggestions" opens a page with that list and nothing to fill in.

**Why this priority**: Checking on a suggestion happens more often than making one, and today it means scrolling past a guide and a form.

**Independent Test**: With suggestions in every state, open "My suggestions" from the avatar menu on a phone and name the state of the newest one without scrolling.

**Acceptance Scenarios**:

1. **Given** a person with suggestions, **When** they choose "My suggestions" in the avatar menu, **Then** a page opens that has the list at the top and no form or guide.
2. **Given** that list, **When** the person reads it, **Then** each entry shows title, whether it is a problem or an exam, its state, when it was sent, and whether it has an answer they have not seen.
3. **Given** suggestions of which one was sent back for changes, **When** the person opens the list, **Then** that one comes before those that wait or are decided.
4. **Given** that page, **When** the person wants to suggest something else, **Then** one press leads to the form.
5. **Given** a person without suggestions, **When** they open the page, **Then** it says what suggestions are for and offers to make one.
6. **Given** a person who may not suggest anything now, **When** they open the page, **Then** they still see the list of what they sent earlier.

---

### User Story 5 - A suggester sends something new (Priority: P2)

Someone wants to suggest a problem or an exam. The page for that has the form without a list below it, and a way to the list.

**Why this priority**: The form must keep working and must not become a dead end once the list has left.

**Independent Test**: Send a suggestion and reach it in the list from the confirmation.

**Acceptance Scenarios**:

1. **Given** the page with the form, **When** a signed-in person opens it, **Then** it shows no list of suggestions, but a link to "My suggestions" near the title, with the number of unseen answers if there are any.
2. **Given** a suggestion that was just sent, **When** the confirmation shows, **Then** it leads to that suggestion and to the list.
3. **Given** the page for asking for an organization, **When** a signed-in person opens it, **Then** it shows no list of suggestions, but a link to their requests in "My organizations".

---

### User Story 6 - An administrator keeps track of requests to join (Priority: P2)

An administrator or deputy opens the requests of the organization and sees beside each list, such as "Waiting" and "Ignored", how many requests are in it.

**Why this priority**: Without the numbers one has to open every list to learn whether there is anything in it, and ignored requests are forgotten.

**Independent Test**: With 3 waiting, 2 ignored and 4 decided requests, compare the numbers with the lists, then ignore one and accept one.

**Acceptance Scenarios**:

1. **Given** requests in several lists, **When** an administrator or deputy opens the requests, **Then** every list shows its number at once, without being opened.
2. **Given** the numbers, **When** the person accepts, rejects, ignores a request or moves one back, **Then** the numbers of both lists concerned are right without a reload.
3. **Given** ignored requests, **When** the person looks at the avatar and the tab "Requests to join", **Then** their numbers still count the waiting ones only.
4. **Given** an empty list, **When** the person looks at it, **Then** it shows 0.

### Edge Cases

- **Nothing waits**: the area with invitations and requests is not shown at all, so that "My organizations" is as short as before.
- **Invitation answered elsewhere**: answering in the bell, on the organization's page or in another tab removes it from the section at the next look. Answering one that is no longer open says so and removes it.
- **Invited to a dissolved organization**: the invitation is neither listed nor counted. After a restore it is again, if it has not expired.
- **Organization is full, or accepting fails**: a message gives the reason, and the invitation stays.
- **Organization that hides itself from lists**: the invited person sees its name in the section; nobody else learns of it.
- **Request to join of a dissolved organization**: it is not listed, and is again after a restore.
- **Request decided while its sender withdraws it**: the decision stands, the person is told, and the area is brought up to date.
- **Request to join sent before the invitation**: the person becomes a member at once, as before, and no invitation appears.
- **Several kinds at once**: all are in the same area in the order of FR-001, each clearly labelled, as an invitation asks for an answer and a request usually only for patience.
- **Somebody else decides at the same time**: the numbers beside the lists are right again at the latest when the person acts or returns to the page.
- **Withdrawn organization request**: it is listed with the earlier requests, not with those that wait.
- **Request that was accepted, whose organization no longer exists or whose sender has left**: it stays among the earlier requests and does not pretend to lead to an organization.
- **Old addresses**: a bookmark of the form page still opens the form. Links in notifications to a single suggestion or request keep working.
- **People who may only edit a draft made from their suggestion**: their way back leads to the list, not to the form.
- **Not signed in**: "My suggestions" asks the person to sign in and brings them back to the list.

## Requirements *(mandatory)*

### Functional Requirements

**Waiting area on the organizations page**

- **FR-001**: "My organizations" MUST begin with one area for what is pending between the viewer and organizations: waiting invitations first, then open organization requests, then the requests to join that wait. Without any of them, the area MUST NOT be shown.
- **FR-002**: Each invitation MUST show the organization's name as a link to it, who invited, and the last day on which it can be accepted, and MUST be answerable there. Invitations MUST be ordered by that day, the nearest first.
- **FR-003**: Only invitations that can be accepted at that moment MUST be listed: not answered, withdrawn or expired ones, nor those of dissolved organizations.
- **FR-004**: After an answer, the area, the list of organizations and all counts MUST be right without a reload.
- **FR-005**: Each open organization request MUST show the organization's name, which of the two kinds it is, its state, and when it was sent, and lead to its page. One that needs the sender's changes MUST stand out and come first among the requests.
- **FR-006**: Accepted, declined and withdrawn organization requests MUST stay reachable for their sender from "My organizations", apart from the open ones and without taking up space until asked for. One with an unseen answer MUST be shown in the area itself, whatever its state, until it was seen.
- **FR-007**: Only the invited person MUST see an invitation in this area, and only the sender an organization request or a request to join. The server MUST decide this.

- **FR-022**: Each request to join that the viewer sent and that nobody decided MUST show the organization's name as a link to it, that it waits, and since when, and MUST be withdrawable there after a confirmation. An ignored one MUST NOT differ from a waiting one in any way, in what is shown or in what the server sends. Decided and withdrawn ones MUST NOT be listed.

**Management of an organization**

- **FR-023**: Each list of requests to join in the management of an organization MUST show the number of requests in it, 0 included, before it is opened, to administrators and deputies only. A number MUST equal the number of entries that the list shows.
- **FR-024**: The numbers MUST be right without a reload after the viewer decided, ignored or moved a request. The badges on the avatar, the menu entry and the tab "Requests to join" MUST keep counting waiting requests only.

**My suggestions**

- **FR-008**: "My suggestions" MUST be a page of its own that contains neither the form nor the guide for suggesting. The avatar menu and every other link named "My suggestions" MUST lead there.
- **FR-009**: It MUST list the viewer's suggested problems and exams and no organization requests.
- **FR-010**: Each entry MUST show title, kind, state, when it was sent, and a mark for an unseen answer, and lead to the suggestion. If a reviewer has answered, it MUST show when.
- **FR-011**: Suggestions that need the viewer's changes MUST come first, then the rest from newest to oldest, across all pages of the list.
- **FR-012**: The page MUST have one action that leads to the form. With an empty list it MUST explain what suggestions are for, next to that action.
- **FR-013**: The list MUST be open to every signed-in person, also to one who may not suggest anything at present.
- **FR-014**: The pages with the forms MUST NOT contain the list. Each MUST link near its title to where its results are followed: "My suggestions" for problems and exams, "My organizations" for organizations.
- **FR-015**: The way back from a single suggestion MUST lead to "My suggestions", and from a single organization request to "My organizations". Site staff who came from the review pages keep their way back.

**Counts**

- **FR-016**: Each waiting invitation MUST count as one on the avatar and on "My organizations" until it is answered, withdrawn or expired. Reading its notification MUST NOT remove it from the count.
- **FR-017**: Unseen answers to organization requests MUST count under "My organizations" for the sender and MUST NOT count under "My suggestions". This replaces the first sentence of the clarification on badges in spec 010 for these requests; what administrators see about their organization's right to create problems stays as it is, and an answer MUST count once for someone who is both sender and administrator.
- **FR-025**: Requests to join that the viewer sent MUST NOT count on the avatar or on "My organizations", as there is nothing for the sender to do.
- **FR-018**: The number on the avatar MUST remain the sum of the numbers in its menu, and every counted item MUST be visible on the page where the entry leads, or one step further inside the organization that shows the number.

**General**

- **FR-019**: All of this MUST work in Vietnamese and English, on a phone of 375 px width, with the keyboard and with a screen reader, and in both color themes.
- **FR-020**: No invitation, request, suggestion or notification that exists MUST be lost or change its state.
- **FR-021**: Automated tests MUST cover who sees which invitation and request, the separation of the two lists, their order, the counts before and after each answer, that an ignored request to join cannot be told from a waiting one, and the numbers beside the lists of requests.

### Key Entities

- **Invitation**: unchanged. An organization, the invited person, who invited, when it expires, and its state.
- **Organization request**: unchanged. What the sender asked for, its state, the reviewers' answers, and whether the sender has seen them.
- **Request to join**: unchanged. The person, the organization, the reason, when it was sent, its state, and whether it was put aside.
- **Suggestion**: unchanged. The same as above for a problem or an exam.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: From any page, an invited person whose notifications are all read accepts an invitation in at most 3 presses.
- **SC-002**: From any page, a person sees the state of their newest suggestion, and a teacher the state of the organization they asked for, in 2 presses and without scrolling on a phone of 375 px width.
- **SC-003**: No organization request appears under "My suggestions", and no suggestion under "My organizations", in any state.
- **SC-004**: In a check with one item of every kind, the avatar's number equals the sum of its menu and every counted item is found where the menu leads.
- **SC-005**: Every suggestion, organization request and invitation from before the change can be reached afterwards.
- **SC-006**: An administrator tells in 2 presses from the organization's management address how many requests wait and how many were ignored, without opening either list.

## Assumptions

- Invitations are not sent by e-mail, as agreed: anyone who runs an organization could use that to send unwanted mail.
- The organization's page keeps showing the viewer's request to join and the way to withdraw it. The area is a second place for it, not a replacement.
- The numbers are for the lists of requests to join. The other tabs of the management page do not get numbers beyond the badges they have.
- The rule that an organization request to create own problems moves too follows from the reason given for the move: it is about an organization, not a suggestion to the site. Its place on the organization's management page stays.
- What may be suggested, by whom, and how it is reviewed does not change, nor do the pages of the reviewers and of a single suggestion, apart from the way back.
- The bell, the notifications page and the organization's page keep their buttons to answer an invitation.
- The work continues pull request 9, that of spec 010, which is not merged, so that the site never has the badge rules of that spec alone.

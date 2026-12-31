# Feature Specification: More Notifications

**Feature Branch**: none created by this spec; a pull request of its own, after pull request 9

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "Suggest what else the notifications should cover, for example a changed rating after a rated contest, a new rated contest, a new official post." From the list of suggestions the user chose all eleven, and added: "also when the site's source code has an update (a new pull request)."

Today people are notified of results of their submissions, the start of contests they registered for, answers and announcements in contests, support requests, organizations, suggestions, achievements, streaks and restrictions. Nobody is told of a changed rating, a new contest, a post, a reply to a comment, or a contest that moved.

**Terms**

- **Contest** is "kỳ thi" on the Vietnamese site. A **rated contest** is one after which ratings are calculated.
- **Official post**: a post of the site itself, not of an organization and not a member's personal post.
- **Kind**: one row of the table in FR-001. People switch kinds on and off, not single notifications.
- **"What's new" entry**: a short text by site staff about changes of the website that are in use, written for the people who use it.

## Clarifications

### Session 2026-12-30

- Q: Which notifications are added now? → A: All eleven that were suggested, and one for updates of the website.
- Q: Who hears of updates of the website, and of which? → A: Everyone, when site staff publish a "What's new" entry. Single pull requests notify nobody.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A contestant learns what became of the contest (Priority: P1)

After a rated contest a contestant is told the old and the new rating and the place. If a later rejudge changes their score, they are told that too.

**Why this priority**: It is what contestants wait for, and today they have to look again and again.

**Independent Test**: Rate a contest with three participants, rate it again without a change, then rejudge one submission so that one score changes.

**Acceptance Scenarios**:

1. **Given** a rated contest, **When** ratings are calculated, **Then** each rated person gets one notification with old rating, new rating, difference and place, leading to the contest's ranking.
2. **Given** a person rated for the first time, **Then** the notification gives the new rating without a difference.
3. **Given** ratings calculated again, **When** a person's result is the same, **Then** they get nothing; **when** it differs, **Then** the notification says that it was corrected.
4. **Given** an ended contest, **When** a rejudge or new points change a participant's score, **Then** they get one notification with the old and new score, however many submissions were judged again.

---

### User Story 2 - People do not miss a contest (Priority: P1)

People hear of a new rated contest, are reminded an hour before one they registered for, and are told when it moves or is cancelled. Members hear of new contests of their organization.

**Why this priority**: Who is not told that a contest moved misses it.

**Independent Test**: Publish a rated contest, register, move it, let the reminder come, and cancel it.

**Acceptance Scenarios**:

1. **Given** a hidden rated contest, **When** it becomes visible, **Then** those who can take part are notified with name, start and length, and can register from there.
2. **Given** a registered person, **When** the start or the length changes, **Then** they are told the old and the new time.
3. **Given** a registered person, **When** the contest is hidden or deleted before it starts, **Then** they are told that it is cancelled.
4. **Given** a registered person, **When** one hour is left, **Then** they are reminded once.
5. **Given** a contest of an organization, **When** it becomes visible, **Then** the members who can take part are notified, and nobody else.

---

### User Story 3 - People hear of posts, replies and updates (Priority: P2)

People hear of official posts, of replies to their comments, of comments on their posts, and of updates of the website. Members who want to also hear of posts in their organization.

**Why this priority**: It brings people back to a conversation, but nothing is lost if they see it later.

**Independent Test**: Publish an official post, comment on it as one person and reply as two others.

**Acceptance Scenarios**:

1. **Given** an official post, **When** it is published or its time of publication comes, **Then** people are notified once; later edits notify nobody.
2. **Given** a comment, **When** somebody else replies, **Then** its author is notified, and the notification leads to the reply.
3. **Given** an unread notification of a reply, **When** more replies to the same comment come, **Then** the one notification says how many instead of new ones being added.
4. **Given** a post, **When** somebody comments on it, **Then** its authors are notified, grouped in the same way.
5. **Given** a change of the website that is in use, **When** site staff publish a "What's new" entry about it, **Then** people are notified once with its title in their language, and the notification leads to the entry.
6. **Given** a pull request that is opened, merged or in use, **When** no entry was published, **Then** nobody is notified.
7. **Given** a member who switched on posts of organizations, **When** a post appears in one of theirs, **Then** they are notified.

---

### User Story 4 - An invitation is not forgotten (Priority: P3)

An invited person who has not answered is reminded 3 days before the invitation expires.

**Why this priority**: The waiting area of spec 011 shows it already; this helps those who do not look there.

**Independent Test**: Let an invitation come within 3 days of its end, once unanswered and once declined.

**Acceptance Scenarios**:

1. **Given** an invitation without an answer, **When** 3 days are left, **Then** the person is reminded once and can answer from there.
2. **Given** an invitation that was answered or withdrawn, **Then** no reminder comes.

---

### User Story 5 - Everyone decides what they hear (Priority: P1)

In their settings people see every kind of notification in groups and switch each on or off.

**Why this priority**: With twelve more kinds, people who cannot switch them off stop reading all of them.

**Independent Test**: Switch one kind off, trigger it and another one, and check that only the other arrives.

**Acceptance Scenarios**:

1. **Given** the settings, **When** a person opens them, **Then** the kinds are grouped, each with one sentence on when it comes.
2. **Given** a kind that is off, **When** the event happens, **Then** the person gets nothing for it, and nothing later for what happened while it was off.
3. **Given** a change or cancellation of a contest one registered for, **Then** the settings say that this always comes.

### Edge Cases

- **Contest shown, hidden and shown again, or post published again**: nobody is notified a second time of the same thing.
- **Contest or post made visible shortly after a mistake is corrected**: the notification names what is there when it is read; if it was hidden again it leads nowhere and is no longer shown.
- **Contest created or shown less than an hour before its start**: who registers then gets the notification of the start, not a reminder as well.
- **Several changes of the time in a row**: an unread notification is replaced by one with the first old and the latest time.
- **Contest moved after the reminder**: the reminder comes again for the new time, also when that is the first time again.
- **Rated contest of an organization**: does not exist (spec 010). A contest that is shown to several organizations notifies a member of more than one once.
- **Contest that turns rated after it was announced**: people are notified once, when it is both visible and rated.
- **Later contests whose ratings follow from an earlier one**: a person gets one notification that their rating was corrected, not one for each contest.
- **Reply by oneself, or to a hidden or deleted comment**: nobody is notified. A reply that was deleted before it was read is no longer counted.
- **Reply to a comment on one's own post**: the person gets one notification, as a reply; or as a comment on the post if they switched replies off.
- **During a strict contest or mock exam**: notifications do not reveal anything that the rules of the contest hide, such as a held result.
- **Several changes at once**: one entry can cover them, so that a busy week is one notification.
- **People who have not been on the site for long**: they do not find a pile of old announcements when they return (FR-008).

## Requirements *(mandatory)*

### Functional Requirements

**Kinds**

- **FR-001**: The site MUST notify people of these events:

  | # | Event | Who | At first |
  |---|-------|-----|----------|
  | 1 | rating changed by a rated contest | each person rated | on |
  | 2 | new rated contest visible | everyone who can take part | on |
  | 3 | new official post | everyone | on |
  | 4 | reply to one's comment | author of the comment | on |
  | 5 | registered contest moved or cancelled | who registered | always |
  | 6 | registered contest starts in 1 hour | who registered | on |
  | 7 | new contest in one's organization | its members who can take part | on |
  | 8 | new post in one's organization | its members | off |
  | 9 | comment on one's post | authors of the post | on |
  | 10 | score changed after the end of a contest | participants concerned | on |
  | 11 | invitation expires in 3 days | the invited person | on |
  | 12 | new "What's new" entry | everyone | on |

- **FR-002**: Each notification MUST say what happened without being opened, lead to the place concerned, and be in the reader's language as far as the site writes it.
- **FR-003**: A notification of a new rated contest MUST offer to register, and one of an invitation to answer, without a detour.

**"What's new"**

- **FR-014**: Site staff who may publish official posts MUST be able to write, preview, publish, correct and remove "What's new" entries. An entry MUST have a title and a text in Vietnamese and in English before it can be published.
- **FR-015**: Everyone, also without an account, MUST be able to read the published entries on one page, newest first, each with its date and an address of its own.
- **FR-016**: Publishing MUST notify as kind 12 and not also as an official post. Correcting a published entry MUST notify nobody, and removing one MUST remove its notifications.

**Rules for all kinds**

- **FR-004**: One event MUST notify a person at most once, also if the work behind it is repeated.
- **FR-005**: Nobody MUST be notified of what they did themselves, or of anything they may not open. The server MUST decide this at the time of the event, and MUST NOT show a notification's content if access was lost since.
- **FR-006**: Unread notifications of replies to the same comment, and of comments on the same post, MUST be merged into one with the number.
- **FR-007**: The first use of a kind MUST NOT notify of anything that happened before the kind existed.
- **FR-008**: Notifications to everyone (2, 3, 12) MUST NOT be shown to a person once they are older than 30 days, or if they are older than the account.
- **FR-009**: Sending to everyone MUST NOT delay the action that causes it, nor slow the site noticeably for others.

**Settings**

- **FR-010**: Every kind MUST have its own switch in the settings, except 5, which MUST be listed as always on with the reason. Existing switches MUST keep their values.
- **FR-011**: The settings MUST group the kinds and say in one sentence when each comes, in both languages, and MUST be usable at 375 px width, by keyboard and with a screen reader.
- **FR-012**: Notifications that exist already and have no switch today, such as those of organizations, MUST keep coming as before.

**Tests**

- **FR-013**: Automated tests MUST cover for each kind who gets it and who does not, that a repetition sends nothing, that its switch works, and the merging of FR-006.

### Key Entities

- **Notification**: unchanged in meaning. A person, the kind, what happened, where it leads, and whether it was read; new is the number of merged events.
- **"What's new" entry**: title and text in both languages, author, whether and when it was published.
- **Preference**: per person and kind, on or off.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of the twelve events reaches all people it concerns within 5 minutes, and nobody else.
- **SC-002**: Repeating any of the events' causes without a change adds no notification.
- **SC-003**: A registered person learns of a new start time from the bell in 1 press.
- **SC-004**: A person finds and switches off any kind in at most 4 presses from any page.
- **SC-005**: Publishing a contest or a post takes no noticeably longer than today with 50,000 accounts.

## Assumptions

- Notifications appear on the site only. E-mail and push messages to devices are not part of this.
- Votes, being overtaken in the ranking, single new problems and the slow loss of rating over time get no notification, as they would come too often.
- Personal posts of members are not announced to everyone.
- Entries are written by hand. Nothing is taken from pull requests or commits, whose titles are in technical English.
- The work starts after pull request 9, on which kinds 7, 8 and 11 rest, and is a pull request of its own.

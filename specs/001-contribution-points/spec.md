# Feature Specification: Contribution Points for Content Makers

**Feature Branch**: `acsfid/contribution-points`

**Created**: 2026-12-28

**Status**: Draft

**Input**: User description: "Use Part 1 of specs/contribution-points-input.md": make contribution points reward the people who make and test content, let admins set the values, show users where their points come from, and fix the errors in today's totals.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Totals that are correct (Priority: P1)

A user who reports bugs, writes comments and posts, or suggests problems sees a total that always matches what they did. Today a contributive ticket is worth 10 points until the next vote turns it into 5, votes on a blog post arrive late, and an accepted suggestion adds nothing until someone votes on the user's content.

**Why this priority**: Every other story builds on the total. New sources on top of a wrong total would only make the errors bigger.

**Independent Test**: With only the existing sources, change tickets, votes and suggestions in different orders and check that the total is the same as adding up the sources by hand.

**Acceptance Scenarios**:

1. **Given** a user with 0 points, **When** staff mark their ticket contributive and someone then upvotes their comment, **Then** the total is 10 and then 11.
2. **Given** a blog post in good standing, **When** a reader upvotes it, **Then** each author's total rises by 1 at once.
3. **Given** a user's suggested problem, **When** it becomes public, **Then** the user's total rises by 20 at once, with no other action.
4. **Given** a ticket marked contributive, **When** staff remove the mark, **Then** the 10 points are taken away at once.
5. **Given** totals stored before the release, **When** the feature is released, **Then** every user's total is corrected without anyone starting it.

---

### User Story 2 - Points for making and testing content (Priority: P1)

A person who writes, curates or tests problems and contests, or writes editorials, earns contribution points for that work once it is available to everyone.

**Why this priority**: This is the main reason for the feature: today this work earns nothing.

**Independent Test**: Give users different roles on public, hidden and organization-only items and compare their totals with the values table.

**Acceptance Scenarios**:

1. **Given** a public problem with an author, a curator and a tester, **When** totals are up to date, **Then** they have earned 20, 10 and 5 points.
2. **Given** a contest with an author, a curator and a tester, **When** it ends, **Then** they earn 30, 15 and 10 points, and nothing before that: on their profiles at once, in rankings within 12 hours.
3. **Given** a user who is both author and tester of one problem, **When** totals are up to date, **Then** they earn 20 points for it, not 25.
4. **Given** a user who suggested a problem and is its author, **When** it is public, **Then** they earn 20 points for it, not 40.
5. **Given** a user who wrote a public problem and its published editorial, **When** totals are up to date, **Then** they earn 20 + 10 points.
6. **Given** three authors of one public problem, **When** totals are up to date, **Then** each earns the full 20 points.
7. **Given** a public problem that gave points, **When** it is hidden, deleted or made private to an organization, or a role is removed, **Then** the points are taken away: on profiles at once, in rankings within 12 hours.

---

### User Story 3 - Seeing where points come from (Priority: P2)

Anyone who opens a profile sees how its contribution points are made up, by source.

**Why this priority**: Totals will move a lot on release. Without a breakdown, users cannot tell why.

**Independent Test**: Open profiles of users with many, some and no contributions, as a guest, and compare the parts with the total.

**Acceptance Scenarios**:

1. **Given** a user with points from several sources, **When** a guest opens their profile, **Then** each source shows its number of items and its points, and the points add up to the total shown.
2. **Given** a user who is author of a contest that has not ended, **When** anyone else opens the profile, **Then** nothing in the breakdown or total shows that the contest exists.
3. **Given** a user with no contributions, **When** their profile is opened, **Then** it explains briefly how to earn points.
4. **Given** a user whose post has more downvotes than upvotes, **When** the profile is opened, **Then** the negative points are shown as such.

---

### User Story 4 - Admins set the values (Priority: P3)

An admin changes how much each source is worth on one page.

**Why this priority**: The starting values are enough to release. Changing them later without a new release is a convenience.

**Independent Test**: Change one value and check the totals of users who have that source and of users who do not.

**Acceptance Scenarios**:

1. **Given** an admin with permission to change site settings, **When** they open the page, **Then** they see all twelve values now in use.
2. **Given** the tester value for problems is 5, **When** the admin saves 8 and confirms, **Then** each user's total rises by 3 for each problem that gives them the tester award, and other totals do not change.
3. **Given** the confirmation is open, **When** the admin cancels, **Then** no value and no total changes.
4. **Given** one invalid value among several edits, **When** the admin saves, **Then** nothing is saved and the page names the invalid value.
5. **Given** a user without that permission, **When** they try to open the page or change a value, **Then** they are refused.
6. **Given** a saved change, **When** an admin reads the audit log, **Then** it shows who changed the values and when.
7. **Given** a total that is wrong for any reason, **When** the admin presses "Recalculate all" and confirms, **Then** every total is corrected without changing any value, and the page says how many users changed.

### Edge Cases

- **Votes at the same time**: two votes on content by one author arrive together; both are counted.
- **Values saved during votes**: no total is left on the old values.
- **Contest end moved**: if an ended contest is extended into the future, its points are taken away until it ends again.
- **Values reordered by an admin**: if a tester is worth more than an author, a person with both roles gets the tester value, because the highest value wins.
- **Equal values**: when two of a person's roles on one item have the same value, the item is shown once, under the first that applies in this order: author, curator, tester, suggestion.
- **Recalculation started twice**: two admins press the button at the same time, or during votes; the totals are the same as after one run.
- **Value 0**: the source adds nothing, and every other source works as before.
- **Clones and imports**: a copied problem or contest gives points under the same rules once the copy itself counts.
- **Editorial of a hidden problem**: it gives nothing, even if the editorial itself is public.
- **Stored values damaged or missing**: the starting value is used for each one that is not valid, and totals stay consistent with the breakdown.

## Requirements *(mandatory)*

### Functional Requirements

**Calculation**

- **FR-001**: The system MUST calculate a user's contribution points as the sum of the sources below, with these starting values:

  | Source | Starting value |
  |---|---|
  | Problem: author / curator / tester | 20 / 10 / 5 |
  | Contest: author / curator / tester | 30 / 15 / 10 |
  | Editorial: author | 10 |
  | Accepted problem suggestion | 20 |
  | Accepted exam suggestion (spec 009, FR-027) | 5 |
  | Ticket marked contributive | 10 |
  | Comment score, per point | 1 |
  | Blog post score, per point | 1 |

- **FR-002**: The total MUST be allowed to be negative.
- **FR-003**: A person MUST receive at most one award per problem and one per contest: the highest-valued of their roles on it. An accepted suggestion counts as a role on that problem.
- **FR-004**: An editorial MUST be treated as an item separate from its problem.
- **FR-005**: Each person who shares a role on an item, or authorship of a blog post, MUST receive the full points.
- **FR-006**: Only these items MUST count:
  - a problem, including a suggested one, that is public and not private to an organization;
  - a contest that is visible, has ended, and is not private to an organization or to chosen users;
  - an editorial that is public and past its publish date, on a problem that counts;
  - a blog post that is visible, past its publish date and not in an organization;
  - a comment that is not hidden;
  - a ticket that is marked contributive.
- **FR-007**: When an item stops counting or a role is removed, its points MUST be taken away.

**Freshness**

- **FR-008**: The total MUST reflect a vote, a change to a ticket's contributive mark, a saved change to a problem (such as making a suggested problem public, hiding it or changing its roles), and a change of values as soon as that action completes. Pages kept in the site's short-lived page cache (guest views and rankings) may show the old total for up to 30 seconds more.
- **FR-009**: Every other change MUST show in the total on the profile at the next page load and in rankings within 12 hours, including changes caused only by time passing, such as a contest ending or a publish date being reached.
- **FR-010**: On release, the system MUST recalculate every existing user once without manual action.
- **FR-011**: Simultaneous actions MUST NOT cause points to be lost, counted twice or left on old values.

**Admin settings**

- **FR-012**: Users with the permission that guards other site settings MUST be able to view and change all twelve values on one page. The system MUST refuse everyone else.
- **FR-013**: The system MUST accept only whole numbers from 0 to 1000. If any value is invalid, it MUST save none of them and say which is wrong.
- **FR-014**: Before saving, the page MUST warn that totals and rankings will change and ask for confirmation.
- **FR-015**: Each saved change and each manual recalculation MUST appear in the audit log.
- **FR-021**: Users who may change the values MUST be able to start a recalculation of all users from the same page, after a confirmation, without changing a value. The page MUST show that it is running, then how many totals changed or that it failed.

**Breakdown**

- **FR-016**: Every profile that a visitor may open MUST show points and number of items for each of: problems, contests, editorials, comments, blog posts, tickets and suggestions.
- **FR-017**: The points in the breakdown MUST add up to the total shown beside it.
- **FR-018**: The breakdown MUST show only counts and points. It MUST NOT name or link to items, and MUST NOT include items that do not count.
- **FR-019**: A profile with no contributions MUST show a short explanation of how to earn points.
- **FR-020**: All new texts MUST be available in Vietnamese and English, and both the breakdown and the settings page MUST be usable on a phone.

### Key Entities

- **Contribution total**: one whole number per user, used on profiles and in the contributors ranking. Always derived from the sources, never edited by hand.
- **Contribution source**: one of the seven groups in the breakdown, with a number of items and points.
- **Point values**: the eleven numbers that admins can change; one set for the whole site.
- **Role**: the link between a person and a problem or contest (author, curator, tester, or suggester of a problem), or an editorial (author).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For 100% of users, the total equals the sum of the breakdown and a calculation by hand from the values table, whatever the order of the actions before it.
- **SC-002**: 100% of votes, ticket marks, saved problem changes and saved value changes are visible to a signed-in user on the affected profile at the next page load, and to guests and in rankings within 30 seconds.
- **SC-003**: 100% of other changes are visible on the affected profiles at the next page load (guests: within 30 seconds) and in rankings within 12 hours.
- **SC-004**: Before a contest ends, no visitor can learn from any total or breakdown that a person works on it.
- **SC-005**: A visitor can tell from the profile alone which source gives a user the most points.
- **SC-006**: An admin can change a value in under 1 minute, without a new release.
- **SC-007**: On release day, every user's total is correct within 5 minutes of the new version starting.

## Assumptions

Confirmed by the project owner on 2026-12-28:

- An access code does not make a contest private: it still counts.
- An editorial past its "valid until" date still counts.
- Restricted or banned users keep their points. Who appears in rankings does not change.
- The author of a problem and of its editorial gets both awards.
- Rankings may be up to 12 hours behind for changes other than votes, tickets, problems and values (changed from 5 minutes on 2026-12-28: a check twice a day is enough).

Chosen as defaults:

- The number of contributive tickets may be public, because it shows neither their subject nor their content.
- Rankings will shift on release: problem setters gain, and authors of organization posts lose points. Maintainers compare totals before and after the release.

Out of scope:

- Points for anything else, such as lessons, clarifications or organization work.
- Changes to performance points or ratings.
- History or notifications of point changes.
- New limits on who can be given a role.

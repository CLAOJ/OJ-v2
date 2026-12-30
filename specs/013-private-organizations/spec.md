# Feature Specification: Private Organizations and Paused Requests

**Feature Branch**: none created by this spec; a pull request of its own, after spec 012

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "Add a button 'Private group' to the settings of an organization. People outside cannot find the organization by link or search in the interface; only people in it see it and can open it. Add a button 'Do not accept requests to join'. While it is on, the organization gets no new requests, and the old ones are no longer among what waits for an answer: like ignoring them, but without marking them as ignored."

Today an organization can be "unlisted": it is missing from the list, but anyone with the link can open it, see its members and ask to join. And requests to join cannot be stopped: an administrator can only answer or ignore them one by one.

**Terms**

- **Private group** ("Nhóm riêng tư"): the new setting. An organization with it on is **private**.
- **Requests paused**: the state while "Do not accept requests to join" ("Không nhận yêu cầu tham gia") is on.
- **Unlisted** ("Không công khai"): the setting of today. It stays as it is.
- **Outsider**: anyone, signed in or not, who is neither a member, nor invited with an invitation that still waits, nor site staff who may manage organizations.
- **Administrator** and **deputy**: as in spec 010.

## Clarifications

### Session 2026-12-30

- Q: Who besides members may open the page of a private organization? → A: People with a waiting invitation, who see only its introduction, and site staff who may manage organizations.
- Q: What happens to the public problems and contests of an organization that becomes private? → A: They all become for members only, and the administrator is warned before.
- Q: What if a public contest is running, or outsiders are registered for a coming one? → A: The setting cannot be turned on until those contests have ended or are cancelled.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A class keeps to itself (Priority: P1)

An administrator turns on "Private group". From then on outsiders find no trace of the organization, and members use it as before.

**Why this priority**: It is the main wish, and a private group that shows through in one place is not private.

**Independent Test**: Turn it on for an organization with members, a post, a contest and a problem. Look for it as a guest, as a signed-in outsider, as a member and as an invited person.

**Acceptance Scenarios**:

1. **Given** a private organization, **When** an outsider opens the link to it or to any page below it, **Then** they get the same "not found" page as for an organization that does not exist.
2. **Given** a private organization, **When** an outsider searches for its name or looks through lists, filters, rankings and profiles, **Then** its name, logo and number of members appear nowhere.
3. **Given** a private organization, **When** a member opens it by link or from "My organizations", **Then** everything works as before.
4. **Given** a person with a waiting invitation, **When** they open the organization from it, **Then** they see its introduction and can accept or decline. After declining, or when the invitation ends, they are an outsider.
5. **Given** a member who leaves or is removed, **Then** they are an outsider at once.
6. **Given** the setting is turned off, **Then** the organization is as visible as it was before, unlisted if it was unlisted, and so are the problems and contests that the setting had closed.
7. **Given** an organization with public problems and contests, **When** an administrator is about to turn the setting on, **Then** a warning lists them and says that outsiders lose access, and nothing changes until they confirm. **When** they confirm, **Then** all of them are for members only.
8. **Given** a public contest of the organization that is running, or a coming one that an outsider is registered for, **When** an administrator tries to turn the setting on, **Then** it stays off, and the page names each such contest with its end and says what can be done.

---

### User Story 2 - An organization stops taking requests (Priority: P1)

An administrator turns on "Do not accept requests to join". New requests are refused, and those that wait no longer ask for attention.

**Why this priority**: A full class should not have to answer strangers one by one.

**Independent Test**: With two waiting requests and one ignored request, turn it on, try to send a third request, and turn it off again.

**Acceptance Scenarios**:

1. **Given** requests are paused, **When** an outsider opens the organization's page, **Then** instead of the button to join they read that it accepts no requests at the moment.
2. **Given** a page that was opened before the pause, **When** the person sends a request from it, **Then** it is refused with the same reason and nothing is stored.
3. **Given** two waiting requests, **When** the pause begins, **Then** they leave all number badges and notify nobody. They stay in "waiting", not in "ignored", with a note that requests are paused.
4. **Given** paused requests, **When** an administrator or deputy opens the list, **Then** they can still accept, reject or ignore each one.
5. **Given** the pause ends, **Then** the requests that are still undecided count in the badges again, with their old dates. Those ignored before stay ignored.
6. **Given** a paused organization, **When** an administrator or deputy invites a person, **Then** the invitation works as always.

---

### User Story 3 - The two settings are understood before they are used (Priority: P2)

An administrator sees beside each switch what it does, and what it does to people who are already waiting.

**Why this priority**: Both settings hide things, so a wrong idea of them is noticed late.

**Independent Test**: Give the settings page to someone who does not know the feature, on a phone, and ask what each switch does.

**Acceptance Scenarios**:

1. **Given** the settings, **When** an administrator looks at them, **Then** each switch has one sentence on its effect, and "Private group" says how it differs from "unlisted".
2. **Given** "Private group" is on, **Then** "unlisted", "open to everyone" and "do not accept requests" cannot be changed, and the page says that they follow from it. Their own values are kept for when it is turned off.
3. **Given** requests are waiting, **When** an administrator is about to turn on either setting, **Then** the page says how many requests it concerns.
4. **Given** a private organization, **When** a member opens its page, **Then** a mark says that it is private.

### Edge Cases

- **Request that waits when the organization becomes private**: it is treated as paused. The sender still sees it under "My organizations" with the name they already knew, and can withdraw it, but the name leads nowhere.
- **Open organization that turns on the pause**: nobody can join by themselves any more, as that would go around the setting. Invited people can.
- **Public problem or contest that also belongs to another organization, or a public problem of the site used in a contest of the organization**: it is not closed, as it is not the organization's alone. The name of the private organization is not shown with it.
- **Outsider who solved a problem that is closed now**: their submissions, points and ratings stay.
- **An outsider registers, or a contest starts, between the warning and the confirmation**: the setting stays off and the page names the contest.
- **Outsider in a virtual run of a contest that is over**: does not hold up the setting, or outsiders could prevent it for good. The run ends when the contest is closed; the warning says so.
- **A problem or contest becomes public between the warning and the confirmation**: the administrator is shown the new list and confirms again.
- **Contest whose participants must be members**: outsiders read that it is for members of certain organizations, without the name.
- **Link copied by a member**: leads outsiders to "not found"; signing in as a member opens the page that was asked for.
- **Member of a private organization, seen by outsiders**: the profile, rankings and lists of people do not name the organization.
- **Someone creates an organization with the same name or address**: the refusal says only that it cannot be used.
- **Old notifications to outsiders that name the organization**, for example "you are no longer in": stay, since the person knew it.
- **Two administrators change settings at the same time**: the last one saved counts, and nothing is half applied.
- **Dissolving and restoring**: a restored organization has the settings it had.

## Requirements *(mandatory)*

### Functional Requirements

**Private group**

- **FR-001**: Administrators MUST be able to turn "Private group" on and off in the settings of their organization. Deputies and members MUST NOT. Site staff who may manage organizations MUST be able to as well.
- **FR-002**: While it is on, every page and every answer of the site about the organization MUST be, for an outsider, the same as for one that does not exist. The server MUST decide this, not only the interface.
- **FR-003**: For outsiders the organization MUST NOT appear in the list of organizations, search, suggestions while typing, filters, rankings, profiles, problems, contests, posts, the home page, public numbers, or what is offered to search engines.
- **FR-004**: Members, invited people while their invitation waits, and site staff who may manage organizations MUST be able to open it. An invited person MUST see only its introduction (name, logo, description, number of members) and the invitation to answer, not its members, posts, problems or contests.
- **FR-005**: Being private MUST include being unlisted and having requests paused. Turning it off MUST bring back the values that these settings had before.
- **FR-006**: Losing membership MUST end access at once, also in pages that are open, as soon as they load anything.

- **FR-017**: Turning it on MUST make every public problem and contest that belongs to this organization alone visible to its members only. Before that, a warning MUST list them with their number, say what outsiders lose, and need a confirmation. The server MUST refuse the change without it.
- **FR-018**: While it is on, problems and contests of the organization MUST NOT be made public, and the refusal MUST say why. Turning it off MUST make those public again that the setting had closed, unless somebody changed their visibility since; the page MUST say how many before.

- **FR-019**: The server MUST refuse to turn it on while a public contest that belongs to this organization alone is running, or is to come and has an outsider registered. The refusal MUST name each contest, with its link and its end, and say that the setting is possible once it has ended or is cancelled. A coming contest without outsiders MUST NOT prevent it and is closed as in FR-017.

**Requests paused**

- **FR-007**: Administrators MUST be able to turn "Do not accept requests to join" on and off, with the same rights as in FR-001.
- **FR-008**: While it is on, the server MUST refuse new requests and joining without a request, with a reason that the page shows in the reader's language. Invitations MUST go on working.
- **FR-009**: Undecided requests MUST then be left out of every badge and number of things to do, for administrators and deputies. They MUST stay in the "waiting" list with sender, reason and date, and MUST NOT become ignored.
- **FR-010**: The "waiting" list MUST say that requests are paused, and still show how many it holds. Accepting, rejecting, ignoring and withdrawing MUST go on working.
- **FR-011**: The sender MUST NOT be notified of the pause. They MUST still see the request as waiting and be able to withdraw it.
- **FR-012**: Turning it off MUST bring undecided requests back into the badges without notifying administrators of each one again.

**Settings and release**

- **FR-013**: Each switch MUST have one sentence on its effect, and the page MUST name the number of waiting requests concerned, in Vietnamese and English, usable at 375 px width, by keyboard and with a screen reader.
- **FR-014**: At release both settings MUST be off for all organizations, and nothing about existing organizations or requests MUST change.
- **FR-015**: Each change of the two settings MUST be recorded with who and when, like the actions in spec 010 (FR-019).
- **FR-016**: Automated tests MUST check each place of FR-003 for a guest, an outsider, an invited person, a member and site staff, and each rule of FR-007 to FR-012, FR-017 to FR-019.

### Key Entities

- **Organization**: gains two settings, private and requests paused, both off at first. While private, it remembers which problems and contests the setting closed.
- **Request to join**: unchanged. Whether it counts follows from the organization, not from a mark on the request.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a walk through every place of FR-003, an outsider finds a private organization in none.
- **SC-002**: An administrator turns on either setting in at most 3 presses from the page of the organization, and one more where a warning has to be confirmed.
- **SC-003**: After requests are paused, the badge shows none of them at the next page load, and after the pause exactly those still undecided.
- **SC-004**: Members do everything they did before in the same number of steps after their organization becomes private.
- **SC-005**: Turning a setting on and off again leaves the organization, its requests, problems and contests exactly as they were.

## Assumptions

- Site staff who may manage organizations still see private ones, to handle abuse and support.
- "Unlisted" stays for organizations that want to be reachable by link only.
- "Private" is about the current website. The old version of the site, where it still runs on the same data, treats a private organization as unlisted: it is missing from lists there, but its link still opens. Closing that needs a change of the old version, which is not part of this.
- What members copy or say outside the site is not covered.
- The work rests on the requests, invitations and badges of specs 010 and 011.

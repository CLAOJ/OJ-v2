# Feature Specification: Permission Groups and Name Styles

**Feature Branch**: none created by this spec

**Created**: 2026-12-30

**Status**: Draft

**Input**: User description (Vietnamese, condensed): "The list of permissions of a group shows nothing, and existing groups do not appear until I press 'add group'. A name style can be tied to a permission group: without a group anyone may get it, with a group only its members; people show the style of their group by default. There should be one fixed superuser with all permissions, and all other groups can be customized. When making a group, gather permissions into larger ones, such as add, change and delete of one object, in a screen that is quick to use. In the member editor, move 'superuser' next to the groups and the name style. Banned people, restricted people and admins always have a name style; superusers can customize theirs." Worked out in Part 1 of `specs/permission-groups-input.md`. Added on 2026-12-31: "In the admin area, an item for which one may not see at least one's own does not show in the sidebar."

Permission groups decide what site staff may do, but today they are hard to use. Their page often claims there are none. Permissions are a flat list of about a hundred English names, and some have no effect. Two switches on a person look like two ranks of administrator, on another tab than the groups. And any name style can be given to anyone, so a style proves nothing. The admin menu shows nearly every page to everyone who may enter, also pages that then refuse them.

**Terms**

- **Superuser** ("Quản trị viên cấp cao"): the only fixed role. Holds every permission; several people may have it.
- **Permission group** ("Nhóm quyền"): a named set of permissions that superusers create and change freely.
- **Admin area access** ("Vào được trang quản trị"): a switch on a person, today's "Ban quản trị". Not a role, and it gives no permission by itself.
- **Needs the admin area**: said of a group with a permission that can be used only there. Writing one's own problems, contests, lessons or exams does not need it.
- **Name style** ("Kiểu tên"): how a name looks across the site: colour, weight, line, slant and prefix.
- **Admin menu**: the list of pages at the side of the admin area, and the same list in the drawer on phones.
- **Built-in style**: "banned", "restricted" or "admin". Every other style is **optional**.
- **Restricted**: said of a person who may not submit, join contests, post or comment. A warning or the loss of rewards does not count. **Banned**: the whole account is blocked.
- Roles inside an organization (administrator, deputy, member) are something else.

## Clarifications

### Session 2026-12-30

- Q: Who may enter the admin area once superuser is the only fixed role? → A: It stays a switch on the person, designed so that it is not forgotten when groups change.
- Q: Which style shows for a person in several groups? → A: That of the highest group, in an order that superusers set.
- Q: What about permissions that have no effect because only superusers may do the work? → A: Those for languages, licences and problem types and groups take effect; sensitive work stays with superusers.
- Q: What does choosing permissions look like? → A: One level per object, with single permissions behind it.
- Q: Do banned people get their style by themselves? → A: Yes, and it wins over everything.
- Q: Which styles must always exist? → A: Those for banned people, restricted people and superusers. The others are optional.
- Q: Can superusers change the style they show? → A: Yes. "Admin" is only their default.

### Session 2026-12-31

- Q: Which pages does the admin menu show? → A: Only those where the person may see something, at least what is their own. All others are left out, not greyed.
- Q: When a release adds a permission to an existing level, do groups and people at that level get it by themselves? → A: No. It is in the picker at once, and those at that level are marked "new permission"; a superuser grants or dismisses it with one tap.
- Q: How soon does the admin menu follow a change of permissions for someone who has the admin area open? → A: Without a reload: when they move to another page, when they come back to the tab, and as soon as a page refuses them; within one minute at the latest while they use it.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Groups and permissions always show (Priority: P1)

A superuser opens the page of permission groups, from anywhere, and sees every group and every permission.

**Why this priority**: It is a bug that makes the page useless, and can be fixed before everything else.

**Independent Test**: Open the members page, the editor of a member and the groups page in every order, without reloading.

**Acceptance Scenarios**:

1. **Given** existing groups, **When** the groups page is opened after the members page and the editor of a member, **Then** all groups are listed, and opening one shows its permissions.
2. **Given** the groups page was opened first, **When** the members page and the editor are opened, **Then** both work and offer all groups.
3. **Given** the list cannot be loaded, **Then** the page says so and offers to try again. It does not say that there are no groups.
4. **Given** the editor of a member, **Then** every group is visible at once, ticked or not.

---

### User Story 2 - A group is set up in a minute (Priority: P1)

A superuser creates a group by choosing one level for each object, and refines it only where needed.

**Why this priority**: It is the main work with groups, and today it takes minutes and knowledge of internal names.

**Independent Test**: Create "Problem setters" from nothing, then a copy of it that also handles tickets, on a computer and on a phone.

**Acceptance Scenarios**:

1. **Given** a new group, **When** the superuser sets Problems to "Own" and Comments to "Manage", **Then** two taps are enough, and the summary says what the group will be able to do.
2. **Given** a level is set, **When** the row is opened, **Then** it shows each single permission with a name in the reader's language, and which of them are on.
3. **Given** a group whose permissions match no level, **Then** the row says "Custom". **When** the group is saved without a change, **Then** its permissions are the same as before.
4. **Given** a special permission such as deleting submissions, **When** a level is chosen, **Then** it stays as it was. It is switched only by itself in the opened row, and the closed row says that it is on.
5. **Given** an existing group, **When** the superuser copies it, **Then** a new group starts with its permissions, without its members or name style.
6. **Given** unsaved changes, **When** the superuser leaves, **Then** they are asked first. **When** saving fails, **Then** what they chose is still there.

---

### User Story 3 - A person's access is in one place (Priority: P1)

A superuser opens one tab of a member and sees and changes everything that decides what this person may do and how the name looks.

**Why this priority**: Spread over three tabs, access is granted by halves.

**Independent Test**: Make someone a moderator with a name style, then a superuser, then an ordinary member again, without leaving the tab.

**Acceptance Scenarios**:

1. **Given** the tab "Nhóm & Quyền", **Then** it holds, in this order, superuser, groups, admin area access, name style, and permissions for this person alone.
2. **Given** a person in two groups, **When** they are made superuser and this is confirmed, **Then** the tab says that they have everything. **When** it is taken back, **Then** the two groups count again.
3. **Given** two superusers who take the role from each other at the same moment, **Then** at least one of them keeps it.
4. **Given** several changes in the tab, **When** one of them is refused, **Then** none is applied, the reason is shown and the input stays.
5. **Given** a person who may edit members but is not a superuser, **When** they open the tab of an ordinary member, **Then** they can change only the name style.

---

### User Story 4 - Admin area access is not forgotten (Priority: P1)

When groups change, access to the admin area follows visibly, and the superuser has the last word.

**Why this priority**: A new moderator who cannot get in, or a former one who still can, is what the separate switch leads to.

**Independent Test**: Add and remove a member from both pages, change the permissions of a group, and look for people whose access does not fit.

**Acceptance Scenarios**:

1. **Given** a person without access, **When** a group that needs the admin area is ticked, **Then** the switch goes on in the form, with a note that names the group, before anything is saved.
2. **Given** a person with one such group, **When** it is unticked, **Then** the switch goes off with a note. **When** another such group is left, **Then** it stays on.
3. **Given** the superuser sets the switch against the groups, **Then** the choice is kept and a warning beside it says what does not fit, with one tap to correct it.
4. **Given** the groups page, **When** a member is added or removed, **Then** the same proposal is made there and can be declined.
5. **Given** a group that starts to need the admin area, **When** it is saved, **Then** the page lists its members without access and offers to give it to all of them.
6. **Given** the members page, **Then** people whose access does not fit their permissions are marked, and can be listed by a filter.

---

### User Story 5 - A name style stands for a group (Priority: P2)

A superuser ties a style to a group. Its members show it by themselves, and nobody else can have it.

**Why this priority**: It gives styles a meaning, but needs groups and the tab of story 3 first.

**Independent Test**: Tie one style to a group and leave another free. Try to give both to a member of the group and to somebody else.

**Acceptance Scenarios**:

1. **Given** a style tied to "Teachers", **When** a person joins the group, **Then** their name shows it without further work. **When** they leave, **Then** it is gone.
2. **Given** a tied style, **When** somebody tries to give it to a person outside its groups, by whatever way, **Then** it is refused.
3. **Given** a style without a group, **Then** it can be given to anyone.
4. **Given** a person in two groups with styles, **Then** the style of the higher group shows. **When** the order changes, **Then** the name follows.
5. **Given** a group without a style, **Then** it is skipped, and the next group decides. **Given** no group has one, **Then** the name has its rating colour as today.
6. **Given** a style that people outside a group have, **When** it is about to be tied to that group, **Then** a warning gives their number and names. After confirmation they go back to "Automatic".
7. **Given** a superuser, **Then** their name shows "admin" by default, and it can be changed to no style, a free style or the style of a group they are in.

---

### User Story 6 - Banned and restricted people are always recognizable (Priority: P2)

Whoever is banned or restricted shows the style for it, without anyone setting it.

**Why this priority**: It mostly works today, but the styles can be deleted, and then a ban leaves no trace on the name.

**Independent Test**: Ban and restrict people with a chosen style, a group style and a superuser style, and end each ban by hand and by time.

**Acceptance Scenarios**:

1. **Given** a person with any style, **When** they are banned in any way the site offers, **Then** their name shows "banned".
2. **Given** a banned person, **When** the ban is lifted or runs out, **Then** they show again what they had, or "Automatic" if they may no longer have it.
3. **Given** a person who is both restricted and banned, **Then** "banned" shows; when only the ban ends, "restricted" shows.
4. **Given** the page of name styles, **When** somebody tries to delete a built-in style or to save it without any mark, **Then** it is refused with the reason.
5. **Given** a banned or restricted person, **Then** the editor shows the style as locked and says why.

---

### User Story 7 - Every permission offered works (Priority: P2)

A superuser gives a group the care of languages, licences or problem types, and its members can do that work.

**Why this priority**: Without it, some choices in the picker promise what the site then refuses.

**Independent Test**: Sign in as a member of a group with only these permissions and carry out each kind of work.

**Acceptance Scenarios**:

1. **Given** a group with the permissions, **When** a member adds, changes or deletes a language, licence, problem type or problem group, **Then** it works.
2. **Given** a group without them, **Then** the same work is refused and not offered.
3. **Given** work that stays with superusers, **Then** the picker does not offer it.
4. **Given** a release brings a new permission, **Then** the picker offers it for groups and for a single person without further work, with a name in both languages and a place in an object.
5. **Given** a group at "Manage" for Comments, **When** a release adds a permission to that level, **Then** the group does not get it, its row still says "Manage" with the mark "new permission", and one tap grants or dismisses it.

---

### User Story 8 - The admin menu shows only what one may see (Priority: P2)

Someone with admin area access finds in the menu the pages they can work with, and no others.

**Why this priority**: Groups can now be small, such as one for languages only. Their members would search a menu of more than thirty pages, most of which refuse them.

**Independent Test**: Sign in as members of groups with one level for one object each, and compare the menu with what each page answers.

**Acceptance Scenarios**:

1. **Given** a person with admin area access whose only level is Languages "View", **When** they open the admin area, **Then** the menu has the overview and Languages, and no other page.
2. **Given** a person with Problems "Own" and nothing for contests, **Then** Problems shows and Contests does not.
3. **Given** a part of the menu, such as System, without any page for this person, **Then** its heading does not show either.
4. **Given** a superuser, **Then** every page shows.
5. **Given** a person has the admin area open, **When** they get or lose a permission and then move to another page or come back to the tab, **Then** the menu follows without a reload.
6. **Given** a phone, **Then** the drawer shows the same pages as the menu on a computer.

### Edge Cases

- **Banning or deactivating the last active superuser**: refused, like taking the role away.
- **A group is deleted**: the dialog gives the number of members who lose permissions, and says which style would no longer be tied to any group and so be free for anyone. The proposal on admin area access applies to its members.
- **A tied style of a person who leaves the group and later comes back**: they are on "Automatic" and the earlier choice is not remembered.
- **An optional style is deleted**: those who chose it go back to "Automatic"; the page gives their number first.
- **A style is given to a group that already has one**: it replaces the earlier one, and the page says so.
- **A superuser stops being one**: a chosen style stays if they may still have it. "Automatic" then follows their groups. The proposal on admin area access applies.
- **A group holds permissions that the site does not use**: they are not offered, stay as they are, and a line gives their number.
- **Two superusers edit the same group**: the second to save is told that it changed, and nothing is overwritten without their consent.
- **Permissions for a person alone need the admin area**: they count for the switch and its warning like those of a group.
- **A person has access but no permissions at all**: marked as "can enter, but nothing needs it"; nothing is taken away without a decision. Their admin menu has only the overview.
- **A built-in style is missing from the stored settings**: its original look is used.
- **Many members lack access after a change to a group**: the page gives the number, and the list can be scrolled.
- **A new permission is special**: it is offered in the opened row, and no group or person is marked for it.
- **A new permission is dismissed**: the mark goes for that group or person. The row then says "Custom", and the permission can still be chosen later.
- **A new permission is granted and needs the admin area**: the proposal on admin area access applies.
- **A person may add something but was not given "view"**: the page shows in the menu if it opens for them.
- **A page serves several objects**, such as problem types and problem groups: it shows if one of them may be seen.
- **Somebody has only "own" and owns nothing yet**: the page shows, with an empty list.
- **Somebody loses the permission for the page they are on**: the page leaves the menu, what they typed stays on the screen, and the server refuses to save it. Whoever loses admin area access altogether can open no other page there.
- **The permissions cannot be read again**, such as without a connection: the menu stays as it was until the next try.
- **Somebody opens the address of a page that is not in their menu**: the server decides, as today. Leaving a page out of the menu protects nothing by itself.

## Requirements *(mandatory)*

### Functional Requirements

**Lists**

- **FR-001**: The groups page, the members page and the member editor MUST show all groups, and the first and last also all permissions, whichever page was open before.
- **FR-002**: Loading, "there are none" and "could not be loaded" MUST be told apart. A failed load MUST offer to try again.

**Choosing permissions**

- **FR-003**: The picker MUST have one row per object, gathered under Content, Community, Judging and System, and one tap MUST set its level:

  | Object | Levels |
  |---|---|
  | Problems; contests | None / Own / All |
  | Lessons; exams | None / Write / Publish |
  | Submissions; posts and site updates; comments and comment locks; tickets | None / View / Manage |
  | Members; organizations and classes | None / View / Manage |
  | Problem types and groups, contest tags, licences | None / View / Manage |
  | Judges; languages | None / View / Manage |
  | Pages, menu and redirects; site settings | None / View / Manage |
  | Suggestions; achievements | None / Manage |
  | Audit log | None / View |

- **FR-004**: A level MUST include those before it. "Manage" MUST cover adding, changing and deleting, except for special permissions.
- **FR-005**: Special permissions MUST be marked, and MUST be switched only one by one in the opened row. They are at least: deleting submissions, rejudging in bulk, rating a contest, locking a contest, restricting or deactivating a member, and setting a member's password. The closed row MUST say which are on.
- **FR-006**: Ordinary permissions that match no level MUST show as "Custom", except while a new permission waits for a decision (FR-040). Choosing a level MUST then replace only the ordinary permissions of that row.
- **FR-007**: The picker MUST offer a search over names in both languages, a filter for what is on, and starting from a copy of another group.
- **FR-008**: A summary of what the group can do and of the unsaved changes MUST stay in view. Everything MUST be saved together.
- **FR-009**: Every permission offered MUST have a name in Vietnamese and English that says what it allows, and MUST have an effect. Permissions the site does not use MUST NOT be offered, and saving MUST keep those a group holds.
- **FR-039**: Every permission that the site checks MUST be offered in the picker, for groups and for single people, or be left out on purpose with a reason. A new one MUST NOT be releasable without its object, its level or the mark "special", its names in both languages, and whether it needs the admin area. It MUST be available after the release without a step by hand.
- **FR-040**: A new permission MUST NOT be given to anyone by itself. Groups and people at a level that it joins MUST be marked, on the groups page and in the member editor, until a superuser grants or dismisses it for them. Until then the row MUST keep the name of its level.
- **FR-010**: Saving over a change that somebody else made meanwhile MUST need the person's consent.

**What permissions allow**

- **FR-011**: Holders of the permission MUST be able to add, change and delete languages, licences, problem types and problem groups.
- **FR-012**: Managing groups, their order and their members, making superusers, signing in as somebody else, managing "Sign in with CLAOJ" apps, and all other work that is for superusers only today and not named in FR-011 MUST stay for superusers only. The server MUST decide this.
- **FR-013**: Before the release there MUST be a list of the groups and people who gain abilities through FR-011.

**One person's access**

- **FR-014**: The tab "Nhóm & Quyền" MUST hold superuser, groups, admin area access, name style and permissions for this person alone, in this order. These settings MUST NOT be on other tabs.
- **FR-015**: Superuser MUST be the only fixed role. It MUST NOT be possible to edit, rename or delete it. Giving or taking it MUST need a confirmation.
- **FR-016**: At least one active superuser MUST remain at all times, also under simultaneous changes. Nobody MUST be able to take the role from themselves.
- **FR-017**: Permissions for one person alone MUST stay possible, with the same picker, folded away unless there are some.
- **FR-018**: The tab MUST be saved as a whole or not at all, and the input MUST be kept after a failure.
- **FR-019**: People who may edit members but are not superusers MUST be able to change only the name style in this tab, and as today MUST NOT be able to edit people with admin area access or superusers.

**Admin area access**

- **FR-020**: Access MUST stay a switch on the person. Superusers MUST always have access, with the switch shown on and locked.
- **FR-021**: Whenever a change of groups or permissions makes a person start or stop needing the admin area, the page MUST propose the fitting value, name the reason, and let the superuser decide before saving. This MUST hold in the member editor, for members added or removed on the groups page, for a group whose permissions change, and for a group that is deleted.
- **FR-022**: Access that does not fit the permissions MUST be shown beside the switch with one tap to correct it, and on the members page as a mark and a filter.

**Name styles**

- **FR-023**: The built-in styles MUST always exist. Superusers and others who may change site settings MUST be able to change how they look, but nobody MUST be able to delete them, tie them to a group, give them by hand, or save them without at least one mark that sets the name apart.
- **FR-024**: An optional style MUST be able to belong to any number of groups, and a group MUST have at most one. Only superusers MUST be able to tie them, from the style or from the group.
- **FR-025**: The server MUST refuse to give a tied style to a person in none of its groups. A person who leaves the last of them MUST go back to "Automatic" at once.
- **FR-026**: A person's style MUST be "Automatic" (the default), "No style" or a chosen optional style. The editor MUST offer only what the person may have, each with a preview of their name.
- **FR-027**: What shows MUST be decided in this order: "banned", "restricted", the person's choice, and for "Automatic" first "admin" for a superuser, then the style of the highest group that has one, then the rating colour.
- **FR-028**: "Banned" and "restricted" MUST be applied and removed by themselves with every way of banning or restricting, and the earlier choice MUST come back if it is still allowed.
- **FR-029**: Superusers MUST be able to put the groups in order by dragging and with buttons. The order MUST affect only name styles.
- **FR-030**: A changed style, group or order MUST be visible across the site within one minute. Names of permission groups MUST NOT be shown to people outside the site staff.

**Admin menu**

- **FR-035**: The admin menu MUST show a page only to people whose permissions let them see something on it, at least what is their own. Other pages MUST be left out, not greyed. The overview MUST show to everyone with admin area access.
- **FR-036**: The menu and the server MUST agree: every page in the menu opens for this person, and every page of the menu that would open for them is in it. Pages for superusers only MUST show to superusers only. A page MUST NOT be releasable in the menu without saying which permissions open it.
- **FR-041**: The menu MUST follow a change of the person's permissions, groups, superuser role or admin area access without a reload: when they move to another page, when they come back to the tab, and as soon as a page refuses them for lack of permission, and at the latest within one minute while they use the admin area. Input that is not saved MUST stay.
- **FR-037**: A heading without pages MUST NOT show. The number beside a page, such as open reports, MUST NOT be fetched for people who do not see the page.
- **FR-038**: The short menu of people without admin area access, such as problem setters, MUST stay as it is.

**All parts**

- **FR-031**: At release nobody MUST lose or gain admin area access, no style is tied, and every chosen optional style stays. Only two kinds of names may look different: superusers without a style get "admin", and people with "admin" who are not superusers become "Automatic".
- **FR-032**: Every change to groups, their order, access, superusers and styles MUST be recorded in the audit log with who and when.
- **FR-033**: All of it MUST be in Vietnamese and English, usable at 375 px width without scrolling sideways, by keyboard and with a screen reader, in light and dark.
- **FR-034**: Automated tests MUST cover opening the pages in every order, each rule of FR-005, FR-006, FR-009, FR-011, FR-012, FR-016, FR-018, FR-019 and FR-021, each step of FR-027, FR-036 for every page of the menu, FR-039 for every permission, FR-040 and FR-041.

### Key Entities

- **Permission group**: name, permissions, members, place in the order, and at most one optional name style.
- **Permission**: belongs to an object and to a level or is special; has a name in both languages; says whether it needs the admin area and whether the site uses it.
- **Name style**: its look, built-in or optional, and the groups it belongs to.
- **Person's access**: superuser or not, groups, permissions of their own, admin area access, and the choice of name style.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In every order of opening the admin pages, 100% of groups and permissions show without a reload.
- **SC-002**: A superuser who knows the site sets up a "problem setters" group from nothing in under 1 minute, and from a copy in under 20 seconds.
- **SC-003**: No permission offered is without effect when each is tried alone, together with admin area access where it is needed.
- **SC-004**: After any change to groups, everyone whose access does not fit is found by the filter on the members page.
- **SC-005**: Making a member a moderator with access and name style takes at most 4 taps after opening their editor, saving included.
- **SC-006**: In a check of all people, no tied style shows for anyone outside its groups, and everyone banned or restricted shows the style for it.
- **SC-007**: For each level of each object given alone with admin area access, 0 pages in the menu refuse the person, and 0 pages that would open are missing.
- **SC-008**: After every release, 100% of the permissions the site checks are offered or left out on purpose, and nobody has gained one without a decision by a superuser.
- **SC-009**: After a change of permissions, the menu of a person who is using the admin area is right within one minute, without a reload.

## Assumptions

- "Superuser" is one role that several people can hold, not one single person.
- Superusers follow the same rule for tied styles as others; they can join a group if they want its style.
- Members do not choose their own name style; site staff do.
- What admin area access opens besides the admin area today, such as the rule on two-step sign-in, stays the same.
- The levels rest on the permissions that exist. Which single permission belongs to which level is settled in planning, within FR-003 to FR-005.
- Leaving pages out concerns the admin menu. The numbers, panels and shortcuts on the overview stay as they are.

**Out of scope**: roles inside organizations, new kinds of permissions, conditions such as "only on weekdays", and memberships that end by themselves.

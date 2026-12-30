# Permission groups and name styles: input for Spec Kit

Decided on 2026-12-30. Part 1 is the input for `/speckit-specify`. Part 2 is for `/speckit-plan`.
Delete this file once both have run.

## Part 1: for /speckit-specify

Make permission groups the one place that decides what site staff may do: fix the empty lists, make
permissions quick to set, tie name styles to groups, and keep a single fixed role, the superuser.

### Why

- The page of permission groups often says there are no groups, and shows no permissions, although
  both exist. They appear only after a group is created or the page is reloaded.
- Permissions are a flat list of about a hundred English names. Setting up a group takes minutes.
- Some permissions do nothing: a group may hold "change license", but only a superuser can do it.
- Two switches on a person, "Ban quản trị" and "Quản trị viên cấp cao", look like two ranks of
  administrator. They sit on another tab than the groups, and the name style on a third.
- Any name style can be given to anyone, so a style does not prove a role.

### Terms

- **Superuser** ("Quản trị viên cấp cao"): the only fixed role. Holds every permission. Several people
  may have it. It cannot be edited, renamed or deleted.
- **Permission group** ("Nhóm quyền"): everything else. Superusers create and change them freely.
- **Admin area access** ("Vào được trang quản trị"): a switch on a person, today's "Ban quản trị". It is
  not a role and gives no permission by itself.
- **Name style** ("Kiểu tên"): colour, weight and prefix of a name across the site.
- Roles inside an organization (administrator, deputy, member) are something else and do not change.

### 1. Lists that always show (bug, P1)

1. The groups page shows all groups and all permissions, whichever admin page was open before.
2. The members page and the member editor work whichever admin page was open before.
3. Loading, "there are none" and "could not load" are three different states. A failed load never
   reads as an empty list, and offers a retry.
4. The member editor shows every group at once, ticked or not, not behind an "add" menu.

### 2. Setting permissions quickly (P1)

1. The picker has one row per object, and one tap sets its level:

   | Object | Levels |
   |---|---|
   | Problems | None / Own / All |
   | Contests | None / Own / All |
   | Lessons, exams | None / Write / Publish |
   | Submissions | None / View / Manage |
   | Posts and site updates | None / View / Manage |
   | Comments and comment locks | None / View / Manage |
   | Tickets | None / View / Manage |
   | Members | None / View / Manage |
   | Organizations and classes | None / View / Manage |
   | Problem types and groups, contest tags, licences | None / View / Manage |
   | Judges, languages | None / View / Manage |
   | Pages, menu, redirects, site settings | None / View / Manage |
   | Suggestions, achievements | None / Manage |
   | Audit log | None / View |

2. A level includes the ones before it. "Manage" covers add, change and delete.
3. A row opens to show its single permissions. Special ones (rejudge in bulk, rate a contest, restrict
   a member, set a password, delete submissions) are never switched on by a level without being named
   in the row. Dangerous ones are marked.
4. Single permissions that match no level show as "Custom". Opening and saving a group without a
   change alters nothing.
5. Rows are gathered under Content, Community, Judging and System. There is a search over names in
   both languages, a filter "only what is on", and "copy from another group".
6. A summary stays in view: what the group can do, and what changed since the last save. Permissions
   are saved together with one button, not one by one on each tap.
7. Every permission has a name in Vietnamese and English that says what it allows.
8. Permissions the site does not use are not offered. If a group holds some, they are kept, and a line
   gives their number.
9. On a phone, the whole picker works with one thumb and without scrolling sideways.

### 3. Permissions that work (P1)

1. A group with the permission can add languages, add, change and delete licences, and add, change and
   delete problem types and problem groups. Today these are for superusers only.
2. Only superusers can: manage permission groups and who is in them, make superusers, sign in as
   someone else, manage "Sign in with CLAOJ" apps, and do anything else that is superuser-only today and
   not named in 1. The picker does not offer these.
3. Before the release, a list shows which groups and people gain abilities through 1.

### 4. One place for a person's access (P1)

1. One tab of the member editor, "Nhóm & Quyền", holds in this order: superuser, permission groups,
   admin area access, name style, and permissions given to this person alone.
2. **Superuser** on: the tab says that the person already has everything. Groups stay as they are and
   count again when it is switched off. Switching it on or off asks for confirmation.
3. At least one active superuser always remains, also when two people act at the same moment. Nobody
   can take it from themselves.
4. **Permissions for this person alone** stay possible, use the same picker, and are folded away
   unless there are some.
5. The tab is saved as a whole: if one part fails, nothing changes and the input is kept.
6. People who may edit members but are not superusers see the tab and can change only the name style.
   As today, they cannot edit staff or superusers at all.

### 5. Admin area access that is hard to forget (P1)

The switch stays on the person, but it follows the groups unless someone decides otherwise.

1. A group **needs the admin area** if it holds a permission that can be used only there. Writing one's
   own problems, contests, lessons or exams does not need it.
2. Ticking such a group switches access on in the form, with a note naming the group. Unticking the last
   such group switches it off, with a note. Both are visible before saving and can be reversed.
3. If the choice and the groups disagree, a warning stays next to the switch: "has permissions that
   need the admin area but cannot enter it" or "can enter, but no group needs it". One tap fixes it.
4. Adding or removing a member on the groups page asks the same question, already answered as in 2.
5. When a changed group starts to need the admin area, the page lists its members without access and
   offers to give it to all of them. When it stops, it offers the opposite for those with no other need.
6. The members page marks people whose access and permissions disagree, and can filter by it.
7. A superuser always has access; the switch is shown on and locked.
8. Nobody loses or gains access on the day of the release.

### 6. Name styles that belong to groups (P1)

0. **Three styles are built in and always exist**: "banned", "restricted" and "admin" (superusers). The
   site gives them by itself. Superusers can change how they look, but cannot delete them, link them to a
   group, give them by hand, or save them without anything that sets the name apart (colour, weight,
   line, slant or prefix). If one is missing from the stored settings, its original look is used.
   "Banned" wins over "restricted", and both win over any choice. "Admin" is only the default of a
   superuser, who can show something else (3). All other styles are optional:
   superusers decide whether a group has one, and whether a person shows it.
1. An optional style can be linked to any number of permission groups. A group has at most one style, or
   none. The link can be set from the style and from the group.
2. A style without a link can be given to anyone. A linked style can be given only to people in one of
   its groups. The server refuses anything else.
3. A person's name style is one of: **Automatic** (the default), **No style**, or a chosen style. The
   editor offers only the styles the person may have, each with a preview of their own name.
   Superusers have the same choice, for themselves and for each other: Automatic shows "admin", and they
   can show no style, a free style or the style of a group they are in. Someone who stops being a
   superuser keeps their choice if they may still have it; Automatic then follows their groups.
4. For everyone else, Automatic shows the style of their highest group that has one. If none has, the name looks as it
   does today without a style: the rating colour.
5. Superusers put the groups in order by dragging or with up and down buttons. The order decides only the style, not permissions.
6. A person who leaves the group that allowed their chosen style goes back to Automatic at once.
7. Linking a style that people outside the group already have warns first, with their number and names.
   After confirmation they go back to Automatic.
8. Deleting a group says how many members lose permissions, and which style would become free for anyone.
9. **Banned people get the "banned" style by themselves**, at the moment of the ban and whichever way the
   ban was made. Nobody has to set it.
   - It wins over everything: a chosen style, the styles of groups and the superuser style.
   - When the ban is lifted or runs out, the person goes back by themselves to what they had before:
     Automatic, No style or their chosen style, if they may still have it.
   - While the ban lasts, the editor shows the style as locked, with the reason.
   - The "restricted" style works the same way for the restrictions that set it today. A ban wins over it.
10. At release no style is linked, and everyone who has an optional style keeps it as their choice. People without
    one become Automatic. Until a superuser links a style, the only
    names that look different are those of superusers who had no style (they get "admin"), and of
    people who are not superusers but had "admin": they become Automatic.
11. Names of permission groups are not shown to the public. A changed style is visible within a minute.

### Limits

- Texts in natural Vietnamese and in English. Works on a phone, in light and dark.
- Every change to groups, access, superusers and styles is in the audit log.

### Out of scope

- Roles inside organizations.
- Members choosing their own name style.
- New permissions beyond those that exist, and conditions such as "only on weekdays".
- Limits of time on a group membership.

### Success

- A superuser sets up a "problem setters" group from nothing in under one minute, and a copy of an
  existing group in under 20 seconds.
- Any order of opening the admin pages shows the same groups and permissions.
- After any change to groups, nobody has a mismatch in admin area access that the page did not show.
- No permission in the picker is without effect.

### Decisions already taken

- Q: Who may enter the admin area once superuser is the only fixed role? A: It stays a switch on the
  person, designed so that it is not forgotten when groups change (section 5).
- Q: Which style wins with several groups? A: The order of the groups.
- Q: What about permissions that have no effect? A: Make them work; the sensitive ones stay with
  superusers.
- Q: What does the picker look like? A: One level per object.

## Part 2: for /speckit-plan

Found in the code on 2026-12-30.

- **Cause of the empty lists**: one React Query key, two shapes. `['admin-groups']` and
  `['admin-permissions']` hold `{data: [...]}` in `claoj-web/src/app/[locale]/admin/groups/page.tsx:50-58`,
  but the bare array in `admin/users/page.tsx:73` and `components/admin/UserEditorModal.tsx:107-115`. With
  the 5-minute `staleTime` of `QueryProvider`, the groups page reads `array.data` and falls back to `[]`;
  the other way round `.map` is called on an object. Use one shared hook per key. The test must open
  the pages in both orders with one `QueryClient`. Not yet reproduced in a browser.
- **Schema**: `auth_group` and `judge_profile` must not be altered (constitution I). The order of groups
  and the group-style link need a V2-owned table or the existing name-style JSON in `judge_miscconfig`.
- **`judge_profile.display_rank`** is `varchar(10) NOT NULL DEFAULT 'user'`. `user` can mean Automatic;
  "No style" needs a reserved value. `restriction.Sync` already sets `banned` and `restricted` here and
  `syncFlags` restores the old value; keep that as the only place, and check that every way to ban uses it.
  Today the name-style page can delete the built-in styles, and a ban then shows nothing:
  `loadNameStyles` uses `defaultNameStyles` only when the whole setting is missing, not per style.
  "admin" is a hand-set `display_rank` today; derive it from `is_superuser` when the choice is Automatic.
- **Where the automatic style is worked out**: `buildNameStyles` in `claoj/api/v2/name_styles.go` is
  shared by all pages and cached for 30 s. Changes to groups and superusers must call `cache.Forget` on it.
  Check every other reader of `display_rank` (`api/v2/user.go`, `jobs/export.go`).
- **Superuser-only today despite a codename**: `AdminLanguageCreate`, and create, update and delete in
  `admin_license.go`, `admin_problem_group.go`, `admin_problem_type.go`. Language update and delete
  already use permissions. Contest tags and judges do too.
- **Codenames**: `claoj/cmd/dev-seed/content.go` lists those the API checks, without some `add_*` and
  `delete_*` ones for licences and taxonomy. Production has the rows Django made; check them there first.
- **One catalogue** of objects, levels, codenames and "needs the admin area", on the server
  (constitution III, IV). A test should fail when the router uses a codename that is not in it.
- **`is_staff`** also does more than open `/admin`: two-factor rule for admins (`login_gates.go`),
  comments without a solved problem, image upload, offline judges, no self-deletion, protection from
  edits by non-superusers. These stay.
- **Saving the tab** is three parallel requests today (`UserEditorModal.tsx`, `saveMutation`), so it can
  be saved in part. It needs one transaction. The existing endpoints must keep their shapes
  (constitution VI).
- **Hidden permissions**: group updates replace the whole set, so the picker must send back the ids it
  does not show.
- `ListGroups` runs two queries per group.

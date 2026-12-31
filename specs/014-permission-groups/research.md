# Research: Permission Groups and Name Styles

## The empty lists

**Decision**: one hook for each query key, `useAdminGroups` and `useAdminPermissions`.
**Why**: `['admin-groups']` and `['admin-permissions']` held `{data: [...]}` on one page and the bare array on two others. With a stale time of 5 minutes the groups page read `array.data`, got nothing and said that there are no groups.
**Instead of**: two different keys, which would leave the lists out of step after a change.

## Where levels live

**Decision**: a list in Go (`auth/catalogue.go`), sent with `GET /admin/permissions`. A test reads the source and fails when a checked codename is neither in it nor in its list of codenames that are left out on purpose, and when one in it is checked nowhere.
**Why**: the server knows what a permission does and which route needs the admin area, and SC-003 needs a guard against drift.
**Left out on purpose**: `auth.change_group` and `auth.view_permission`. They only allow looking at groups, although their names promise more. `auth.view_group` is offered for that, and now also opens the list of permissions.
**Names**: in the message files, by codename (constitution VII). The search loads the other language when it is first used.

## Needs the admin area

A permission needs it if every route or page where it has an effect is behind `AdminRequiredMiddleware`. Rejudging one submission is, as the button is shown only to staff; changing a comment or a ticket is not.

## Place and style of a group

**Decision**: table `permission_group_setting`, one row per group, with place and style. No row means last, by name, without a style.
**Why**: `auth_group` must not be altered. One row per group gives "at most one style" for free.
**Instead of**: more keys in the JSON of the styles, which two people would overwrite for each other.

## What a name shows

**Decision**: `judge_profile.display_rank` stays the choice: `user` is Automatic, `none` is No style, otherwise a style. `namestyle` works out what shows when the list is built: banned, restricted, a choice that is optional, exists and is allowed, `admin` for superusers, the highest group with a style.
**Why**: nothing has to be migrated. `admin` in the column of somebody who is no superuser simply counts as Automatic. Bans restore the old choice from the baseline, which may no longer be allowed; checking while reading covers that and changes made in SQL.
**And also**: leaving a group or tying a style resets choices that are no longer allowed (`Settle`), so that a choice does not come back later by surprise.
**Seen by others**: within 30 seconds on the next page load, at once after a change made on the admin pages.

## At least one superuser

**Decision**: every way to lose one (role, deactivation, deletion, full restriction) first reads the ids of superusers, locks these rows in the order of their ids, and counts who is left. Those with a full restriction do not count.
**Why**: two changes at the same time then wait for each other. Locking by id does not lock the rest of the table.

## Saving access

**Decision**: `PUT /admin/user/:id/access` in one transaction. The old endpoints for groups and permissions stay for other clients and get the same rules for styles.
**Two people editing a group**: the detail carries a `version`, a hash of name, permissions and style. A PATCH with an old one gets 409. Without one it works as before.

## Who gains abilities

`scripts/permission_groups_preflight.sql` lists groups and people with the permissions for languages, licences and problem types that had no effect. To be run before the merge.

## Which pages the admin menu shows

**Decision**: a list in Go (`auth/admin_pages.go`) says which permissions open a page. `GET /user/me` returns the keys of the pages for this person, and the menu shows these only.
**Why**: the server decides access (constitution III), and a list in the web would be a second copy that drifts, as the present one did.
**Guards**: one test gives each permission, each level and each whole object alone, calls the lists that each page loads and compares 403 with the menu. Another reads `AdminShell.tsx` and fails when a page there is not in the list, or the other way round.
**Several permissions at once**: the page on plagiarism needs a contest one may edit and `judge.moss_contest`.
**Flat pages**: their admin list opened for everyone with admin area access. It now needs `flatpages.view_flatpage` or `flatpages.change_flatpage`; the first joins "View" of pages. The pages themselves stay public.

## When the menu asks again

**Decision**: `useFreshAccess` in the admin area reads `/user/me` on another page, on coming back to the tab, after a 403 (at most every 5 s) and every 45 s while the tab is visible. The answer replaces the user only if something changed.
**Why**: forms must not lose input, so nothing renders again without a change, and an ended session is left to the next real request. A page that was open stays open when the admin area is lost.
**Instead of**: pushing changes to the browser, which needs a connection per admin for something that changes a few times a year.

## New permissions

**Decision**: `known_permission` lists the codenames that the site has seen. When the API starts, one of the catalogue that is not in it is new: its `auth_permission` row is created if missing, and groups and people who are at a level that it joins get a row in `permission_mark`. Granting or dismissing deletes the mark. On the very first start all are taken as known.
**Why**: a new codename needs no step by hand and no date in the code. Marks are stored because "dismissed" has to last.
**Several replicas**: whoever inserts the codename first makes the marks.
**Level**: as in the picker, the lowest level whose ordinary permissions are exactly those held, without counting new ones.
**Not covered**: a known permission that moves to another level. The row then says "Custom".
**Names**: a web test reads the catalogue and both message files, and fails when a permission of the catalogue, an object or a level has no name.

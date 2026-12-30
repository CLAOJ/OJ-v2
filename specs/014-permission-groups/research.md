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

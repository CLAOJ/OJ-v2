# API: Permission Groups and Name Styles

All below `/api`, superusers only unless noted. Ids of people are `judge_profile.id`. "+" marks what is added to an existing answer.

| Route | |
|---|---|
| `GET /admin/permissions` | + per item `object`, `level` (0 for a special permission), `danger`, `needs_admin` when offered; + `objects: [{key, area, levels}]`. Also for `auth.view_group`. |
| `GET /admin/groups` | in their order; + `name_style`, `needs_admin` |
| `POST /admin/groups` | as before; the group goes last |
| `GET /admin/group/:id` | + `name_style`, `needs_admin`, `version`, `missing_access`, `extra_access` (numbers of members) |
| `PATCH /admin/group/:id` | + optional `name_style` ('' for none), `version`, `confirm`. 409 `{code: "changed"}`; 409 `{code: "style_in_use", count, usernames}` without `confirm` |
| `GET /admin/group/:id/deletion` | `{members, extra_access, freed_style}` |
| `DELETE /admin/group/:id?remove_access=true` | also takes access from members who then need none |
| `PUT /admin/group-order` | `{ids}`: all groups; 409 `{code: "changed"}` if the set differs |
| `POST /admin/group/:id/members` | + optional `is_staff` |
| `DELETE /admin/group/:id/members/:userId?is_staff=false` | |
| `POST /admin/group/:id/admin-access` | `{is_staff}`: gives it to members that miss it, or takes it from those that need none; `{changed}` |
| `PUT /admin/user/:id/access` | `{is_superuser, is_staff, group_ids, permission_ids, name_style, version}`, each optional, all or nothing; returns the new `version`. 409 `{code: "changed"}` when `version` (`access_version` of the user detail) is no longer right; 409 `{code: "last_superuser"}`; 400 `{code: "style_not_allowed"}` |
| `GET /admin/user/:id` | + `name_style` (`user`, `none` or a key, never `admin`), `name_style_locked` (`banned`, `restricted` or ''), `name_style_shown`, `name_style_options` |
| `PATCH /admin/user/:id` | `display_rank` follows the same rules |
| `GET /admin/users` | + filter `access=mismatch\|missing\|extra`, + item `access` |
| `GET /name-styles` (public) | same shape; `users` holds what shows |
| `PUT /admin/name-styles` (`judge.change_miscconfig`) | refuses to leave out a built-in style or to save one without a mark; `?version=` of `GET /name-styles`: 409 `{code: "changed"}`; 403 `{code: "style_tied"}` when somebody other than a superuser leaves out a style of a group |
| `PUT /admin/name-style/:key/groups` | `{group_ids, confirm}`; 409 as for a group |

Added on 2026-12-31:

| Route | |
|---|---|
| `GET /user/me` (everyone) | + `admin_pages`: keys of the pages of the admin menu for this person, such as `problems` or `contests/tags`; empty without admin area access |
| `GET /admin/groups` | + `new_permissions` (number) |
| `GET /admin/group/:id`, `GET /admin/user/:id` | + `new_permission_ids` |
| `PATCH /admin/group/:id`, `PUT /admin/user/:id/access` | + optional `dismiss_permission_ids`. Granting is adding the id to `permission_ids`. |
| `GET /admin/flat-pages`, `GET /admin/flat-page/:id` | need `flatpages.view_flatpage` or `flatpages.change_flatpage` |

Languages, licences, problem groups and problem types: create, update and delete check `judge.add_…`, `judge.change_…` and `judge.delete_…`.

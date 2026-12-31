# Data Model: Permission Groups and Name Styles

## New: `permission_group_setting`

| Column | Type | |
|---|---|---|
| `group_id` | bigint, primary key, no auto increment | `auth_group.id` |
| `position` | int, not null, default 0 | 1 is the highest |
| `style` | varchar(10), not null, default '' | key of an optional style, '' for none; index |

No row: after all groups that have one, by name. Deleted with the group.

## New: `known_permission`

| Column | Type | |
|---|---|---|
| `codename` | varchar(150), primary key | `app.codename`, once it was in the catalogue |

## New: `permission_mark`

A new permission that waits for a decision. Primary key: all three columns. Exactly one of `group_id` and `user_id` is not 0.

| Column | Type | |
|---|---|---|
| `group_id` | bigint, not null | `auth_group.id` or 0 |
| `user_id` | bigint, not null | `auth_user.id` or 0 |
| `permission_id` | bigint, not null | `auth_permission.id` |

Goes when the permission is granted or dismissed, when the group or person is no longer at a level that includes it, and with the group.

## Existing, with new meaning

- **`judge_profile.display_rank`**: `user` Automatic, `none` No style, `banned` and `restricted` only by restrictions, otherwise the chosen style. `admin` counts as Automatic.
- **`judge_miscconfig` `display_rank_styles`**: looks by key. `user` and `none` are no keys. `banned`, `restricted` and `admin` are filled in from the defaults if missing.
- **`auth_user.is_staff`**: admin area access.

## Rules

- A style with at least one row in `permission_group_setting` is tied. It may be chosen by people in one of these groups.
- Removing an optional style clears it from groups and from people.
- An access that does not fit is `missing` (needs it, has none) or `extra` (has it, needs none). Superusers always fit.

## Catalogue (code, no table)

Permission: codename, object, level (1 or 2, 0 for special), special, danger, needs the admin area. Objects and levels: FR-003.

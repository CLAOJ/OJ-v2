# Data Model

All tables are new and owned by v2. Every person is a `judge_profile.id`, every organization a `judge_organization.id`.

**`organization_deputy`**: `organization_id`, `profile_id` (primary key together, index on `profile_id`), `appointed_by`, `created_at`. The person is a member and not an administrator.

**`organization_setting`**: `organization_id` (primary key), `members_post` (default off). No row means the defaults.

**`organization_post_ban`**: `organization_id`, `profile_id` (primary key together), `banned_by`, `created_at`. Ends when the person becomes a deputy or administrator; stays when they leave.

**`organization_ignored`**: `organization_id`, `profile_id` (primary key together), `ignored_by`, `ignored_at`. While it exists, requests of the person to join are in the list of ignored ones. Removed by accepting, rejecting, moving back, or joining.

**`organization_invitation`**

| Column | Meaning |
|---|---|
| `id` | primary key |
| `organization_id`, `profile_id` | index together; index on `profile_id` |
| `invited_by` | |
| `state` | `waiting`, `accepted`, `declined`, `withdrawn` |
| `sent_at`, `expires_at` | 30 days apart |
| `answered_at` | nullable |

Shown as expired when `waiting` and `expires_at` has passed.

```text
waiting → accepted | declined | withdrawn     (not after expires_at)
declined → a new row at the earliest 30 days after answered_at
```

**`organization_dissolution`**: `organization_id` (primary key), `dissolved_by`, `dissolved_at`, `erase_at` (index), `erasing_at` (nullable, claim of the loop), `kept` (JSON of what was taken off). While it exists the organization does not exist for anyone but staff.

**`judge_organizationrequest.state`**: `P`, `A`, `R` as before, and `W` for withdrawn.

```text
P → A | R | W        ignored or not
```

**Notification types** (`type` = `organization`): `organizationAccepted`, `organizationRejected`, `organizationInvited`, `organizationRole`, `organizationRemoved`, `organizationDissolved`. With `type` = `suggestion`: `organizationRightAccepted`, `organizationRightDeclined`, `organizationRightChanges`, one for each administrator, linking to the management page.

**Audit log**, resource `Organization`: `ROLE`, `REMOVE`, `ACCEPT`, `REJECT`, `IGNORE`, `DISSOLVE`, `RESTORE`, `ERASE`.

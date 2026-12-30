# Data Model

New table `organization_right`, owned by v2: a row exists while an organization may create problems.

| Column | Type | Meaning |
|---|---|---|
| `organization_id` | primary key | `judge_organization.id` |
| `granted_by` | nullable | `judge_profile.id` of who gave it |
| `granted_at` | datetime | |

A `suggestion` of the new kind `org_problems` is a request for that right. Its `result_id` and `result_code` name the organization from the start. States are those of other suggestions. An organization request that is accepted by itself has `decided_by` empty and an event `created`.

New table `navigation_label`, owned by v2: the name of a tab in one language.

| Column | Type | Meaning |
|---|---|---|
| `navigation_id` | primary key, part 1 | `judge_navigationbar.id` |
| `language` | primary key, part 2 | `en` or `vi` |
| `label` | 40 characters | |

New types of `notification`: `organizationCreated` (to reviewers), `requestedRight` (to reviewers), and `organizationJoinRequest`, parameters `user` and `organization`, link to the management page.

Kept in the browser tab (`sessionStorage`): `problemTrail` = `{ href, name?, items: [{ code, name, solved }] }`, at most one page of a list or one exam.

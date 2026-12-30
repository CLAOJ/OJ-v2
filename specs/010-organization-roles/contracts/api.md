# API

New routes. "Runs" means administrator or deputy. Refusals are `{error, code}`.

| Route | Who | |
|---|---|---|
| `DELETE /organization/:id/request` | sender | withdraws the waiting request |
| `GET /organization/:id/invitations` | runs | with state |
| `POST /organization/:id/invitations` `{usernames}` | runs | up to 50; `{invited, refused: [{username, code}]}`; codes `unknown`, `member`, `waiting`, `declined`, `limit` |
| `DELETE /organization/:id/invitation/:iid` | runs | |
| `POST /organization/:id/invitation` `{accept}` | invited person | codes `expired`, `organization_full` |
| `PUT /organization/:id/role` `{username, role}` | administrator | `admin`, `deputy`, `member`; code `last_admin` |
| `GET /organization/:id/posting` | runs | `{members_post, banned: [username]}` |
| `PATCH /organization/:id/posting` `{members_post?, ban?, unban?}` | runs | usernames |
| `GET /organization/:id/dissolve` | administrator | `{problems, contests, members, running, last_admin}` |
| `POST /organization/:id/dissolve` `{name}` | last administrator | codes `not_last_admin`, `wrong_name` |
| `GET /admin/organizations/dissolved` | `judge.edit_all_organization` | |
| `POST /admin/organization/:id/restore` | `judge.edit_all_organization` | |
| `DELETE /blog/:id` | who may edit a post of an organization | |
| `GET /me/badges` | signed in | `{total, suggestions, organizations: [{id, slug, requests, questions, decisions}], contests: [{key, name, questions}]}` |

Changed routes; existing fields stay.

- `GET /organization/:id`: `viewer_is_deputy`, `viewer_can_post`, `viewer_post_reason` (`off`, `banned`, or empty), `viewer_invitation`; `role` may be `deputy`.
- `GET /organization/:id/requests`: `state=ignored`; `P` leaves ignored ones out; rows have `rejected_before` and `ignored_by`.
- `POST /organization/request/:rid/handle`: `action` also `ignore` and `restore`.
- `POST /organization/:id/leave`: code `last_admin`.
- `GET /organization/:id/overview`: also for deputies.
- `GET /user/me`: `organizations: [{id, name, slug, role, can_post}]`.
- `POST /auth/account/delete`: 409 with code `last_admin` and the organizations.
- `GET /exams`: `taker_count`, `sort=takers`.
- `GET /ratings`: `decay_enabled`.
- `GET /suggestions/eligibility`: `at_once` is false where a proof is needed.

# API changes

- `PATCH /organization/{id}`: administrators of the organization may change `about`, `is_open` and `is_unlisted`. `name`, `short_name` and `slots` still need `judge.change_organization`, otherwise 403.
- `GET /organization/{id}/requests`: `data` is `[]` when there is nothing, never `null`.
- `GET /organization/{id}/overview`: `waiting` has a second group, `join_request`.
- `GET /contest/{key}` has `is_visible`, `GET /problem/{code}` has `is_public`.
- `GET /admin/problems`: sorted by date descending, problems without a date come first.
- `POST /organization/{id}/request` notifies the administrators of the organization.
- `PATCH /organization/{id}`: 403 when an administrator without `judge.change_organization` opens an organization that has a member limit.

## What an organization may create

- `POST /suggestions` with kind `organization`: `content.organization.problems` (boolean) asks for the right to create problems. Without it the organization is created at once, and the answer has `organization_id` besides `id`. `PATCH /suggestion/{id}` answers the same way.
- `POST /suggestions` with the new kind `org_problems`: `content.right` is `{ organization_id, reason }`; the server fills in `name`. 403 `not_org_admin`, 409 `right_held`, 429 `right_waiting` or `right_again`.
- `POST /admin/suggestion/{id}/accept`: `allow_problems` (boolean, default as requested) for an organization; `org_problems` needs only `version`.
- `GET /organization/{id}`: `viewer_rights`: `{ problems, contests, prefix, request, request_mine, again }`; for others than its administrators `problems` and `contests` say what their own permissions allow, and the rest is empty. `request` is the id of the waiting request, `request_mine` whether the viewer sent it, `again` the time after which a refused one may be repeated.
- `POST /organization/{id}/contests`: administrators of the organization need no permission. 403 with `code: problem_not_allowed` for a problem they may not use.
- `POST /organization/{id}/problems`: administrators need `judge.create_organization_problem` or the organization's right.
- `GET|PATCH /admin/contest/{key}` and its other routes for contest editors: also the author or curator of a contest private to an organization they administer.
- `GET|PATCH /admin/problem/{code}` and its data routes: likewise with the organization's right; the answer has `organization_only: true`.
- `GET /organization/{id}/overview`: `rights` is `{ problems, contests }` for the viewer.
- `GET /suggestions/eligibility`: `organization.at_once` is true when a request without own problems needs no decision.
- `PATCH /admin/organization/{id}`: `can_create_problems` gives or takes the right, with `judge.add_organization`. `GET` shows it.

## Navigation tabs

- `PUT /admin/navigation-bars/order`, body `{ ids }` with every tab once: orders the tabs of each parent as they come. 409 when tabs were added or deleted in the meantime.
- `labels` (`{ en?, vi? }`, at most 40 characters each) in the list, detail, `POST` and `PATCH` of tabs; an empty name removes it. `GET /navigation` has it when there is one.
- A tab without `order`, or moved to another parent without one, becomes the last there.

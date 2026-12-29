# API changes

- `PATCH /organization/{id}`: administrators of the organization may change `about`, `is_open` and `is_unlisted`. `name`, `short_name` and `slots` still need `judge.change_organization`, otherwise 403.
- `GET /organization/{id}/requests`: `data` is `[]` when there is nothing, never `null`.
- `GET /organization/{id}/overview`: `waiting` has a second group, `join_request`.
- `GET /contest/{key}` has `is_visible`, `GET /problem/{code}` has `is_public`.
- `GET /admin/problems`: sorted by date descending, problems without a date come first.
- `POST /organization/{id}/request` notifies the administrators of the organization.

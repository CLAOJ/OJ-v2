# API

New, for administrators of the organization and site staff (`CanEditOrganization`); 404 for everybody who may not know of it, 403 (`not_admin`) for other members:

- `GET /api/organization/{id}/privacy`
  ```json
  {"is_private": false, "requests_paused": false, "is_open": true, "is_unlisted": false, "waiting": 2,
   "closing": {"problems": [{"code": "a", "name": "A"}], "contests": [{"key": "c", "name": "C"}], "virtual_runs": 0, "confirm": "5f…"},
   "blocked": [{"key": "d", "name": "D", "start_time": "…", "end_time": "…", "running": true}],
   "reopening": {"problems": 0, "contests": 0}}
  ```
  `is_open`, `is_unlisted` and `requests_paused` are the values of their own, also while private. `waiting` counts undecided requests that nobody ignored. `closing` is empty while private.
- `PATCH /api/organization/{id}/privacy` with `is_private`, `requests_paused`, `confirm`, each optional. Answers like GET. Refusals carry `code` and the current `state`:
  - 409 `contest_running`: contests in `state.blocked` hold it up
  - 409 `confirm`: `confirm` is missing or does not fit `state.closing`

Changed:

- Every endpoint of an organization answers 404 "organization not found" to an outsider of a private one.
- `GET /api/organization/{id}` gains `is_private`, `requests_paused` (in effect) and `viewer_introduction`. If the last is true the viewer is invited: `members`, `admins` are empty and `performance_points` is 0.
- `POST …/join` and `POST …/request`: 409 `requests_paused`.
- `GET …/requests` gains `paused`.
- `PATCH /api/organization/{id}` and `PATCH /api/admin/organization/{id}`: 409 `organization_private` when `is_open` or `is_unlisted` is changed while private. The admin detail gains `is_private`.
- Creating or changing a problem or contest: 409 `organization_private` when it would become public.
- `GET /api/me/organizations/pending`: `join_requests[].organization.reachable` is false when the page cannot be opened.
- `GET /api/user/{user}/pp-breakdown`: `code` and `name` are empty for a problem that the viewer may not see.

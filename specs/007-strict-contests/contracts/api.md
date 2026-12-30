# API Contract

Existing answers only gain fields.

## GET /api/me/contest (new, signed in)

```json
{"now": "…", "contest": {
  "key": "round1", "name": "Round 1", "virtual": false, "spectating": false,
  "strict": true, "delayed_results": false,
  "started_at": "…", "ends_at": "…", "problems": ["aplusb"]
}}
```

`contest` is null without an active contest.

## POST /api/contest/{key}/join

- Body gains `strict` (bool): the choice for a virtual run of a rated or strict contest. Ignored otherwise.
- Joining the active contest again answers 200 and changes nothing.
- 409 `code: "attempt_running"`: an exam runs; `exam: {slug, name}`.
- 409 `code: "contest_running"`: another contest is active; `contest: {key, name}`.
- 403 `code: "contest_left"`: left this strict contest, which still runs.

## POST /api/contest/{key}/leave

Final for a strict live participation; ends a virtual run.

## POST /api/exam/{slug}/attempts

409 `in_contest` gains `contest: {key, name}`.

## GET /api/contest/{key}, GET /api/contests

Gain `strict` (rated or strict mode), `delayed_results` and:

- `counted`: `last`, `best`, or null without delayed results.

The single contest also gains:

- `results_at`: when the viewer's results are due while they are hidden, else null.
- `left`: the viewer may not come back before the end.
- `strict_run`: the viewer's active participation is strict.

## GET /api/contest/{key}/ranking

Gains `results_hidden` (before the end) and `results_pending` (after the end, some are not out yet).

## GET /api/submission/{id}

`held` stays; gains `held_for`: `exam`, `contest` or null.

## GET /api/exam/{slug}

Each problem gains `id`, for the contest form.

## Admin contest create, update, detail

Gain `strict` (bool), `delayed_results` (bool), `counted` (`last` | `best`). 409 when delayed results or `counted` change after the first submission. `POST /admin/contest/{key}/rate` answers 409 while results are held.

## Unlisted and restricted contests

- Admin create, update and detail gain `unlisted`.
- `GET /api/contests` gains `has_access_code`, `is_private` (to people or organizations) and `unlisted` in each item, and `?restricted=0`, which leaves out private and password contests. `GET /api/contest/{key}` gains `has_access_code` and `unlisted`.

# API Contract: Lunar Calendar Switch for Theme Schedules

Permissions of the existing routes are unchanged. `GET /api/site-theme` is unchanged.

## GET and PUT /api/admin/site-theme

- Rows carry `lunar`. In a yearly row, `start` and `end` may be `MM-DD`. `from` and `until` stay solar dates.
- `suggested` rows carry `lunar`, and their `start` and `end` are now `MM-DD` in the theme's own calendar.
- `lunar_last_year` (new): the last lunar year the site knows, 2099.
- Rows without `lunar` are accepted as before the release (see data-model.md). Those may be reordered, and
  answers, here and in the preview, count the rows in the new order.
- 400 codes are now `invalid`, `theme`, `date`, `order` and `too_long`.

```json
{"theme": "hung-kings", "start": "03-08", "end": "03-10", "yearly": true, "lunar": true,
 "from": "2027-04-14", "until": "2027-04-16"}
```

## POST /api/admin/site-theme/preview (new)

Works out unsaved rows. Stores nothing. Needs `judge.view_miscconfig` or `judge.change_miscconfig`, and the
CSRF token as every cookie POST.

Request: `{"schedule": [row, …]}`. Answer, with one entry per row in the same order:

```json
{"rows": [{"code": "", "from": "2027-04-14", "until": "2027-04-16",
           "dated": {"start": "2027-03-08", "end": "2027-03-10"},
           "switched": {"start": "04-14", "end": "04-16"}}],
 "clashes": [{"rows": [1, 2], "from": "2027-04-28", "until": "2027-04-28"}]}
```

- `code`: why the row would be refused, or empty. The rest of a refused row is empty.
- `from`, `until`: solar days of the current or next run; of its only run when it is not yearly, also when past.
- `dated`: that run in the row's own calendar, with years. For turning "every year" off.
- `switched`: that run in the other calendar, without years in a yearly row. Empty if not known there.
- `clashes`: pairs of rows (1-based, the one that goes first is first) with the days they share from today
  through 12 months. Refused rows are left out.
- A solar run from a month into its leap month is switched to end with the regular month.

400 `invalid` when the body has no schedule. Both this route and the PUT take at most 100 rows.

## Clients

Only the admin page reads these admin routes. `claoj-mcp` can take the new spec when it next syncs; what it
already sends keeps working.

# API Contract: Themes for 27/7, Giỗ Tổ Hùng Vương and Trung Thu

No new routes, and fields are only added. The full schemas go to `docs/openapi/openapi.yaml`, where every
list of theme names gains `hung-kings`, `martyrs-day` and `mid-autumn`.

## GET /api/site-theme (public)

```json
{"theme": "hung-kings", "english_theme": "default"}
```

- `theme`: the theme today, as before.
- `english_theme` (new): the theme today for someone who uses the site in English and did not ask for
  Vietnamese occasions.

Both are `default` when the settings are missing or damaged.

## GET /api/admin/site-theme

Adds `english`, always present:

```json
{"mode": "schedule", "theme": "default", "today": "2026-12-29", "active": "noel",
 "schedule": [], "suggested": [], "english": ["valentine", "women-day", "birthday", "halloween", "noel"]}
```

`active` stays the theme that people using Vietnamese see.

## PUT /api/admin/site-theme

The body may carry `english`, a list of theme names. Left out or null, the stored list is kept; `[]` means none.

| Status | `code` | When |
|---|---|---|
| 400 | `invalid` | also when `english` names an unknown theme |
| 400 | `tet` | unchanged |
| 400 | `lunar` (new) | a yearly `hung-kings` or `mid-autumn` row that does not hold its festival day, or reaches more than 30 days from it; `rows` names it |
| 400 | `overlap` | two rows share a day, other than `tet` with `valentine` and `hung-kings` with `reunification` |

Permissions, CSRF and audit log are unchanged. Nothing is stored on an error.

## GET /api/user/me

`profile` adds `"vietnamese_occasions": false`. The answer sets or clears the cookie `vn_occasions` when
the browser's copy is out of date.

## PATCH /api/user/me

The body may carry `"vietnamese_occasions": true`. As with the other fields, only what is sent is written.
The cookie is set or cleared with a successful save. If any field is refused, nothing is saved.

# API Contract: Contribution Points

The paths are as the browser calls them. All four go into `docs/openapi/openapi.yaml`.

## GET /api/user/{user} (existing, one field added)

Public. `contribution_points` keeps its name and type, and is now the live sum of the parts.

```json
{
  "contribution_points": 96,
  "contribution_breakdown": {
    "problems":    { "count": 3,  "points": 45 },
    "contests":    { "count": 1,  "points": 30 },
    "editorials":  { "count": 1,  "points": 10 },
    "suggestions": { "count": 0,  "points": 0 },
    "exams":       { "count": 0,  "points": 0 },
    "tickets":     { "count": 1,  "points": 10 },
    "comments":    { "count": 12, "points": 3 },
    "blogs":       { "count": 2,  "points": -2 }
  }
}
```

All eight keys are always present. No item is named or linked.

## GET /api/admin/contribution-values

Needs `judge.view_miscconfig` or `judge.change_miscconfig`.

```json
{ "values": { "problem_author": 20, "…": 0 }, "defaults": { "problem_author": 20, "…": 0 } }
```

Both objects hold all twelve keys from [data-model.md](../data-model.md).

## PUT /api/admin/contribution-values

Needs `judge.change_miscconfig` and a CSRF token. The body holds all twelve keys.

```json
{ "values": { "problem_author": 20, "problem_curator": 10, "…": 0 } }
```

| Answer | When |
|---|---|
| 200 `{"values": {…}, "updated": 42, "pending": false}` | Saved. `updated` = users whose total changed |
| 200 with `"pending": true` | Saved, but recalculating failed; the loop finishes it |
| 400 `{"error": "contest_tester must be a whole number from 0 to 1000"}` | A value is missing, unknown or invalid. Nothing is saved |
| 401 / 403 | Not signed in / no permission |

Saving the same values again is allowed and changes no value.

## POST /api/admin/contribution-values/recalculate

Needs `judge.change_miscconfig` and a CSRF token. No body. Recalculates every user with the saved
values.

| Answer | When |
|---|---|
| 200 `{"updated": 3}` | Done. `updated` = users whose total changed; 0 means all were right |
| 401 / 403 | Not signed in / no permission |
| 500 `{"error": "…"}` | It failed part way. Finished batches stay correct, and the loop does the rest |

## Descriptions to correct

- The ticket routes that say points move by ±10: the amount is now the `ticket` value.
- The comment and blog vote routes: mention that authors' totals are recalculated.

## Screens

**Profile**: a section beside the performance points breakdown, open to everyone. It lists the
sources with an item count and points, highest first, and shows negative points with a minus
sign. With no contributions it shows how to earn points.

**Admin, "Contribution points" under System**: twelve number fields grouped by source, each with
its default. Saving asks for confirmation and says that totals and rankings will change. When a
save fails, the typed values stay and the message is shown. A separate "Recalculate all" button asks
for confirmation, is disabled while it runs and keeps unsaved values in the form. It then shows how
many totals changed. Without the permission, the menu entry
is hidden and the API refuses.

# API Contract: Occasion Themes

> **Merged with the theme schedule (2026-12-28).** The looks, pictures and visitor choice are as
> described here. The admin page, its API and the stored settings are those of
> `docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md`.

The full schemas are in `docs/openapi/openapi.yaml` (`SiteThemeSettings`, `SiteThemeDays`).

## GET /api/site-theme (public, unchanged shape)

`{"theme": "reunification"}`: the theme to show now, or `default`. Never fails because of the
settings.

## GET /api/admin/site-themes

Needs `judge.view_miscconfig` or `judge.change_miscconfig`.

```json
{
  "manual": "",
  "showing": "default",
  "next_tet": "2027-02-06",
  "order": ["tet", "valentine", "women-day", "…"],
  "themes": {
    "tet": {"auto": false, "from": -14, "to": 6},
    "women-day": {"auto": true, "from": 306, "to": 308}
  }
}
```

`manual` is empty for none. `order` is the calendar order. `next_tet` is empty when not known.

## PUT /api/admin/site-themes

Needs `judge.change_miscconfig`. Body: `manual` and `themes` with all eleven themes. Answers like GET.

| Status | When |
|---|---|
| 400 `unknown theme "x"` | a key that is not a theme |
| 400 `noel: invalid days` | missing theme, or days that do not exist |
| 400 `teacher-day and culture-day would both show on 20/11/2027` | two themes on one day, other than `tet` with `valentine`; the page translates this text, so keep its form |
| 401, 403 | not signed in, or without the permission |

Nothing is stored on an error. A saved change is in the audit log.

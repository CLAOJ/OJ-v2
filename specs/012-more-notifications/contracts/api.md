# API

- `GET /api/notifications`, `GET /api/notifications/unread-count`: leave out what the reader may not open and announcements older than 30 days. Values in `message` name the contest, post or entry as it is now; `ratedContest` and `organizationContest` have `registered` and `open`.
- `GET|PATCH /api/notifications/preferences`: eleven more booleans, named like the columns.
- `GET /api/updates?page=&page_size=`: published entries, newest first; also signed out. `GET /api/updates/{id}`: one; 404 if not published.
- `GET /api/admin/updates`, `POST /api/admin/updates`, `PATCH|DELETE /api/admin/update/{id}`: `judge.edit_all_post`. Body: `title_vi`, `title_en`, `text_vi`, `text_en`, `published`. 400 with `code: "incomplete"` when publishing without all four texts. Deleting removes the notifications.

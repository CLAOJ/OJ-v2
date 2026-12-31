# Quickstart

1. Make a rated contest visible: within a minute others have it in the bell with "Register", the author does not. Hide it: it is gone from the bell. Show it: it is back, not doubled.
2. Register, move the start twice: one unread notification with the first old and the last new time. Hide the contest: "cancelled".
3. Reply twice to a comment, delete one reply: the notification says 2, then 1, and leads to the reply.
4. `/admin/updates`: publishing needs both languages; then `/updates` shows it and the bell tells it.
5. Settings: switch a kind off and trigger it: nothing comes.

Tests: `go test ./announce ./jobs ./api/v2`, the latter also with `EXAM_TEST_DSN`; `npm test`, `npm run i18n:check`, `npm run ui:check`.

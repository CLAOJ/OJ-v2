# Quickstart

Local stack as in `docs/local-testing.md`.

1. As an administrator invite a person. As that person mark all notifications as read: the avatar still counts 1, and "My organizations" starts with the invitation. Accept it: number and invitation go, the organization is listed.
2. Ask for an organization with a proof: it is under "My organizations", not under "My suggestions". As site staff ask for changes: it is marked and counted until it was opened.
3. Ask to join a closed organization, and have a deputy ignore it: the sender sees no difference. Withdraw it in the area.
4. "My suggestions" in the avatar menu opens a list without a form. The form links back to it.
5. As a deputy open the requests to join: each list has its number, which follows every decision.

Tests: `go test ./api/...`, the same with `EXAM_TEST_DSN` for MariaDB, `npm test`, `npm run i18n:check`, `npm run ui:check`.

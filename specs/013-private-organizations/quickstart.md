# Quickstart

`scripts/dev.sh up`, `scripts/dev.sh web`; accounts as in docs/local-testing.md.

1. As administrator of an organization with a public problem and an ended public contest: Manage, Settings, "Private group". The warning lists both; cancel, nothing changed; confirm.
2. As guest and as outsider: the page, `/manage`, `/organizations?search=`, the list of users, the problem and the contest: not found, or not there.
3. As member: everything as before, with the mark "Private".
4. Invite an outsider: they see name, logo, description, number of members and the invitation. Decline: not found.
5. Turn it off: list, problem and contest are back.
6. With a running public contest of the organization: the page names it and the switch stays off.
7. Two waiting requests, then "Do not accept requests to join": the badge is gone, the list has both with a note; an outsider reads that no requests are accepted. Turn it off: the badge shows 2.

Tests: `go test ./...`, api/v2 also on MariaDB, `npx jest`.

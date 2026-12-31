# Local testing with mock data

Runs CLAOJ v2 on one machine with invented data. It needs no v1 bundle, production dump or
Go install: only Docker, Node 20+ and npm.

```bash
scripts/dev.sh up      # database, Redis, API; seeds mock data on the first run
scripts/dev.sh web     # web app on http://localhost:3200 (keep it open)
scripts/dev.sh judge   # optional, 5 GB image: grades submissions
```

| Command | |
|---|---|
| `scripts/dev.sh test` | Go and web tests, schema parity and row locking on MariaDB, i18n, types; `ui:check` only warns |
| `scripts/dev.sh restart` | rebuild the API after a Go change (the web app reloads by itself) |
| `scripts/dev.sh reset` | delete the local data and seed again |
| `scripts/dev.sh logs` / `sql` | API log / MariaDB shell |
| `scripts/dev.sh down` | stop; the data is kept |

The row locking tests in `claoj/contribution` need a server in `CONTRIBUTION_TEST_DSN`. `dev.sh test`
sets it; plain `go test` skips them.

## Accounts

The password of every account is `claoj123`.

| User | |
|---|---|
| `admin` | superuser |
| `setter` | group "Problem Setters"; author of all problems and contests, admin of both organizations |
| `moderator` | group "Moderators": comments, tickets, restrictions; curator or tester of some problems and contests |
| `student` | rated, with a 5-day streak; can still join the running contest |
| `newbie` | no activity: empty states |
| `an_nguyen`, `binh_tran`, … | 15 more students with submissions and ratings |

## Mock data

- 10 problems with real test data, two of them hidden inside the running contest. Each has
  correct and wrong solutions, listed in `claoj/cmd/dev-seed/problems.go`.
- 2 more problems with only a statement: `suggested`, a hidden suggestion by `student`, and
  `orgonly`, private to an organization.
- 6 contests: two rated, one ICPC, one private to an organization, one running (`live`, for
  7 days) and one upcoming (`round3`).
- 7 exams, one of them a draft, two with cutoffs; `student` has two ended mock exams; and 7 problems without tests whose names give exam suggestions.
- About 400 submissions, organizations, blog posts, comments, tickets, editorials, three courses
  (one hidden) with lessons, two tracks and one draft lesson.
- 3 suggestions that wait for a review: a problem by `an_nguyen`, an exam by `chi_le` and an
  organization by `binh_tran`.

Each seed gives the same data, with dates relative to the time of seeding. Run `reset` when the
running contest is over. Profile ids are the auth ids plus 100, so code that mixes up the two
id spaces shows it here.

## Ports

All ports are on `127.0.0.1`: web 3200, API 8081, MariaDB 3307, Redis 6380. Change them with
`WEB_PORT`, `API_PORT`, `DB_PORT` and `REDIS_PORT`, using the same values for every command.
`SERVER_MODE=debug scripts/dev.sh up` logs every SQL statement.

## Differences from production

- **The schema comes from the Go models** (`claoj/cmd/dev-seed/schema.go`), not from Django's
  migrations. It has no foreign keys and only the indexes the models declare. The parity test
  therefore cannot find drift between the models and production here; run it against a copy of
  the production schema for that ([`database.md`](database.md)).
- The browser calls the API on another port instead of through nginx, so nginx's caching and
  routing are not exercised.
- No email, OAuth, R2 uploads or compare50 (plagiarism checks).

`dev-seed` refuses any database that is not called `claoj_dev` on this machine.

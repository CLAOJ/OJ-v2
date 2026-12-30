# Quickstart: Checking Strict Contests and Delayed Results

Setup as in `docs/local-testing.md`: `scripts/dev.sh up`, `web`, `judge`. Tests: `scripts/dev.sh test`.

1. **Strict**: as `admin`, turn strict mode on for `live`. As `student`, join from the list and from the contest page: a warning appears first. Open `/problems`, `/users`, `/contests`: all lead to the contest. Log out and in: still inside. Leave: cannot join again.
2. **Virtual**: join an ended rated contest, and an ended strict one: a choice between strict and not. The bar says "virtual". Joining a second contest or starting an exam is refused with a link.
3. **Ordinary contest**: the contests tab is marked and leads to the contest; other pages open.
4. **Delayed results**: create a contest with it, submit a full and then a wrong solution as `student`. Look as `student`, `an_nguyen`, `setter` and a guest at the submission, lists, scoreboard, statistics and profile: no result. Move `end_time` to now: within a minute results appear and the wrong one counts.
5. **Submission page**: open submissions from practice, a running contest, an ended one and an exam, at 390 px and on a computer.

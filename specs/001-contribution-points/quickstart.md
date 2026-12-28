# Quickstart: checking contribution points

Needs the local stack from [docs/local-testing.md](../../docs/local-testing.md).

```bash
scripts/dev.sh reset     # fresh data
scripts/dev.sh web       # http://localhost:3200, password claoj123
scripts/dev.sh test      # all automated checks
```

Locking is tested against the local MariaDB; `scripts/dev.sh test` must run those tests too.

## 1. Totals are correct (story 1)

1. As `student`, open a ticket. As `admin`, mark it contributive: the total of `student` rises by 10.
2. As another user, upvote a comment by `student`: it rises by 1 more. Before the fix it fell by 4.
3. Upvote a blog post: its author's total rises at once.
4. As `admin`, make the seeded suggestion public: its suggester gains 20 at once.
5. Set a wrong total by hand with `scripts/dev.sh sql`: it is corrected after
   `scripts/dev.sh restart`, because the regular check also runs at start.

## 2. Content makers earn points (story 2)

1. Compare the seeded author, curator and tester of a public problem: 20, 10 and 5.
2. Set the end of the running contest to a minute from now. Its staff gain nothing before the end,
   and 30, 15 and 10 after it: on profiles at once, in the ranking after `scripts/dev.sh restart`.
3. Hide a problem: its points go away at once.

## 3. Breakdown (story 3)

1. As a guest, open the profile of `setter`: the parts add up to the total.
2. Check that the running contest is not counted.
3. Open a profile with no contributions: it explains how to earn points.
4. Repeat at 390 px wide, in Vietnamese and in dark mode.

## 4. Admin values (story 4)

1. As `admin`, set the problem tester value to 8 and confirm: testers gain 3 per problem.
2. Enter 1001: nothing is saved, and the message names the field.
3. As `student`, call the PUT route: 403.
4. With `scripts/dev.sh sql`, set a wrong total, then press "Recalculate all" at once: it reports 1
   changed user (0 if the loop was faster), and the total is right. Press it again: 0.
5. As `student`, call the recalculate route: 403.
6. The audit log shows the change and the recalculations.

## 5. Speed and release

1. With 20,000 generated users, one loop pass takes under 5 seconds and a vote under 50 ms more.
2. Run `cmd/contribution-report` on a copy of production data and give the result to a maintainer
   before the release. It only reads.

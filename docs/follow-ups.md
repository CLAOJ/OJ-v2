# Follow-ups

Open items parked during implementation, one line each, naming the file each lives in.
Nothing here blocks a deploy; each was triaged at a review gate and parked with a reason.
The plans/specs these came from were removed once their phases shipped — see git history.

## 2026-12-03 — `feat/ai-cheat-review` (LLM cheat review)

- `claoj/api/v2/admin_burst.go` (`AdminBurstFlagReport`, route in `claoj/api/router.go`) — burst
  flags no longer produce compare50 report files. The `GET /admin/burst-flag/:id/report/*path`
  endpoint and `jobs.BurstReportDir` are kept only so old flags' files stay viewable; remove both
  once those files are no longer needed.

## 2026-10-09 → 2026-10-10 — `feat/judge-pull-queue` (judge pull-queue)

Carried from the batch reviews and the whole-branch review:

- `claoj/jobs/judge_test.go`, `claoj/jobs/judge_status_test.go` — test-log noise: gorm
  `record not found`/SELECT dumps and `jobs: queued judge task` prints interleave with PASS.
- `claoj/jobs/judge_status.go` — `RunJudgeStatusLoop` calls `time.NewTicker(every)` and panics
  on `every <= 0`; the single caller passes 30 s. Guard if a second caller appears.
- `claoj/jobs/judge_test.go` — tests reassign `db.DB` with no `t.Cleanup` restore (harmless
  while the package has no other tests).
- `claoj/bridge/handler.go` (`handler_test.go`) — no test drives `EventHandler`'s 500 (DB
  error) arm or the malformed-body 400; `readPacket` oversized/corrupt-deflate paths untested.
- `claoj/bridge/handler.go` — truncation guards only `feedback`; `output`,
  `extended_feedback`, `log`/`message` are written unlength-checked (spec scopes the fix to
  `feedback`; the column widths are unverified).
- `claoj/bridge/handler.go` — narrow parked race: an abort-timeout's own
  `submission-terminated` can race a leftover terminal packet into an immediate rejudge's
  event channel; replay-corrected by any later rejudge. Plan-mandated design.
- `docs/deployment.md` (§9.6 step 1) — the asynq inspection loop omits `asynq:{q}:active`;
  in-flight tasks self-heal into `retry`, which is inspected.
- `local/v2.local.env` (claoj-docker main checkout, gitignored) — still sets `BRIDGE_ADDR=:9997`;
  harmless, the backend no longer reads it. **Human step**: delete it.
- `.superpowers/sdd/…/task-1-report.md`, `task-2-report.md`, `task-6-report.md`,
  `task-9-report.md`, `task-10-report.md` — record-only wording errors (wrong line counts, a
  "verbatim" claim vs an extra comment line, `load: 0` framed as a pairing error when it is
  correct idle behaviour). Not re-runnable; noted here so nobody re-derives them.
- Pre-existing backlog, not introduced by this branch, sharpened for the cutover:
  `claoj/main.go` has no SIGTERM shutdown path (`docker stop` hangs to SIGKILL — documented in
  `docs/deployment.md` §9.6), `claoj/api/v2/submission.go:126-129` 404s
  `GET /api/submission/<id>` for non-public problems even for superusers, and
  `claoj/jobs/judge_status.go` never writes `judge_judge.ping`.

## 2026-10-11 — `feat/judge-pull-queue` review fix (abort a queued submission)

Parked by the task reviews and the final review; none blocks the merge:

- `claoj/jobs/judge.go` (`AbortJudgeSubmission`) — the fallback to `cancelProcessing` fires on
  any `deleteTask` error; a non-"active" delete failure followed by a nil cancel returns nil,
  so the row is marked `AB` while the task stays queued and may still be graded. Tighten by
  re-running `getTaskInfo` after a delete failure: nil if gone, cancel only if active,
  otherwise return the delete error.
- `claoj/jobs/judge_test.go` — no test for delete-fails + cancel-fails (the error must
  propagate) or for `deleteTask` returning `ErrTaskNotFound`.
- `claoj/service/submission/submission_service.go` — the doc comment on `Abort` still says
  "being processed"; `ErrSubmissionNotProcessing` and the admin handler's 400 text are
  slightly stale now that `QU` is accepted.
- `docs/deployment.md` §9.6 — `redis-cli -n 2` is hardcoded in Step 1 and Step 4 (the Redis DB
  index is deployment-specific); the AC/WA/CE/TLE bullet has a hard-to-scan nested parenthetical.

## 2026-10-11 — `feat/admin-crud-gaps` (admin CRUD gaps)

Parked by the task reviews and the final review; none blocks the merge:

- Not built, needs its own design: a real (hard) delete for problem, contest, organization and
  user. Their `DELETE` endpoints still only hide the row. Django owns the shared database and
  has v1-only tables and signal handlers (`judge/signals.py`) that a Go cascade would miss.
- `claoj/service/submission/delete.go` — deleting a submission does not rewrite
  `score=-9999` for a disqualified participation and does not update
  `judge_problem.user_count` / `ac_rate` (v1's `submission_delete` signal does both). The Go
  grading path (`claoj/bridge/handler.go` `onGradingEnd`) has the same gaps; there is no Go
  port of `update_stats`.
- `claoj/service/submission/delete.go` — the status check runs outside the delete
  transaction, so a concurrent rejudge could slip in between.
- `claoj/api/v2/admin_judge_crud.go` — the online check and the delete are not atomic; a
  duplicate-name race returns 500 instead of 409 (same in `createAccount`,
  `claoj/api/v2/register.go`). The `judged_on_id = NULL` update is one statement and may hold
  many row locks for a long-lived judge.
- Judge keys are now shown only once, at creation; there is no re-key UI (the API accepts
  `auth_key` on `PATCH /admin/judge/:id` with `judge.change_judge`, judge offline).
- `claoj/middleware/audit.go` — the raw query string is stored unredacted. No admin route
  takes a secret in the query today.
- `claoj/api/router.go` — contest clarification answer/delete sit in the `protected` group
  and are therefore not audited. Other pre-existing admin routes (user update/ban/delete,
  judge block/enable/assignments, ticket assign/notes) are staff-only with no Django permission.
- `claoj/api/v2/admin_user_create.go` — `mail.ParseAddress` accepts `Name <a@b.c>`; no length
  checks on `email` / `full_name`; no test for `RefreshStore.RevokeAllForUser`.
- `claoj/api/v2/contest/contest.go` — `parseInt` uses `Sscanf("%d")`, so `1abc` parses as 1;
  the package's `apiError` passes messages through, unlike `v2.apiError`.
- `claoj/api/v2/id_param_test.go` — no row for the `rid` guard in `HandleOrganizationRequest`.
- `claoj/api/v2/admin_submission.go`, `ticket.go` — 404s return the generic message;
  `AdminTicketDelete` maps any lookup error to 404.
- `claoj-web/src/app/[locale]/admin/users/page.tsx` — the set-password dialog keeps the typed
  password in state until reopened and gives no success feedback; a leftover single-child
  wrapper `div` in the ban modal.
- `claoj-web/src/app/[locale]/admin/judges/page.tsx` — the create dialog can be closed while
  the request is pending, leaving a stale "created" state on reopen.
- New Go files were committed with LF line endings while the working copy is CRLF (cosmetic).
- Manual browser checks of the new dialogs and delete buttons were not run: they need a
  backend and an admin login.

## 2026-12-24 — `feat/lessons` (guided lessons, browser check)

- `claoj-web/src/app/[locale]/admin/lessons/page.tsx` — the stage description shows as raw Markdown
  in the admin list (`/learn` renders it).
- `claoj-web/src/components/common/CodeBlock.tsx` — the Copy button overhangs a one-line block by a
  few pixels and, on phones, covers the end of long lines.
- `claoj-web/src/components/common/CodeBlock.tsx` — in the dark theme a highlighted block
  (`#1e1e1e`, no border) barely stands out from the page (`#1b2427`).

## 2026-12-28 — `occasion-themes` (site themes)

- `claoj/lunar/lunar.go` — the table of the Vietnamese lunar calendar was checked against a published one, not yet
  against the calendar the state prints. Compare the coming years when it is at hand; 2054, 2072 and 2077 each have a
  month whose first day is uncertain (`specs/004-lunar-calendar-toggle/research.md` §1).

## 2026-12-29 — `specs/005-exam-library` (exam library)

To do at release, in this order:

- Check `claoj/exam/places.go` against the National Assembly's 2025 resolution on merging
  provinces: the table was written from general knowledge.
- Deploy the API first (it creates the tables, the permissions and the starting categories),
  then the web app, then `scripts/v2-nginx/v2.conf`.
- Give `judge.edit_exam` and `judge.publish_exam` to the groups that need them (`/admin/groups`).
- Make and publish exams from `/admin/exams/suggestions`; the goal for launch is 60 (SC-001).
- Add the navigation item "Đề thi", path `/exams/`, regex `^/exam` (`/admin/navigation-bars`).
- Copy the new routes to the API description that claoj-mcp holds.

Parked:

- `claoj/api/v2/problem.go` (`publicEditorialCondition`) ignores `valid_until`, so the problem list
  and the editorial tab offer an expired editorial that then answers 404. Exam pages leave it out.
- `claoj/exam/suggest.go` reads every problem name on each request: about 40 ms for today's 290.
  Cache `parse` if problems with an exam name reach the thousands.

## 2026-12-29 — `specs/006-mock-exam` (timed mock exams)

To do at release:

- Released with or after the exam library. Deploy the API first (it adds three tables and two
  columns), then the web app. **All API replicas must be new before the web app**: an old one does
  not know held submissions and would show their results.
- Before going back to an older API, wait until `exam_held_submission` is empty (nobody may start
  or be in an exam mode attempt); the older one would leave those submissions at status `SB` (a
  rejudge fixes them).
- Enter durations, maximum scores and cutoffs for the exams that matter most (`/admin/exams`).
- Copy the new routes to the API description that claoj-mcp holds.

Not done:

- Releasing held results updates a problem's statistics and the student's organizations after every
  submission, like ordinary grading. 1,600 submissions of 200 attempts took 17 seconds with about
  850 submissions per problem; when problems reach some 50,000, do both once per round instead
  (two achievement rules read `ac_rate` and `user_count`, and would then see older values).

## Contests

- `ioi`, `ioi16` and `ecoo` used to differ from v1. Decided: ended contests are not recomputed. Their
  stored scores stay as they are, so avoid rejudging or rescoring single submissions in them; that
  would score those participants by the corrected rules and leave the others.
- A new announcement or answer reaches a contestant on another page only as a number on the bell, up to 30
  seconds later.
- When a contest with delayed results ends, all its results are released at once, with the updates per
  submission described above. At the measured speed 5,000 submissions take about a minute, and
  results of mock exams that are due then wait. Do the updates once per round before such a contest.
- A contest page that is open while an organizer moves the end keeps the old time until it is
  focused or loaded again; the bar above problems follows within a minute.

## Suggestions

- Accepting an exam makes all its drafts within one request, and nginx cuts a request after 60 seconds
  by default. Nothing stays behind then, but a retry fails the same way. An exam near the limit of
  256 MB of tests has not been timed; if one takes that long, raise `proxy_read_timeout` for this route.
- If the server stops in the middle of accepting, the suggestion waits again after 15 minutes, but the
  hidden problems made until then stay and keep their codes. Delete them, or accept with other codes.

## Ways through the site (spec 009)

- Reviewers learn on the site, not by mail or Discord, that an organization was created without a decision.
- With the right to create problems, Python checkers, `custom_judge` and more than 256 MB of tests, 10 seconds
  or 1 GB stay with site staff. tiervnoj runs those Python files in its own process, as root; they could be
  opened to organizations once it runs them in a sandbox.
- The header reads the names and order of its tabs from a cache of one minute.
- Not changed: the default of 100 points for a new problem, although most problems are worth less, and
  the order of the side column on the problem page.
- `ListProblems` in `claoj/service/problem/problem_service.go` puts undated problems first, so the default sort
  of the admin list cannot use the `date` index. Pick the ids of the page first if the list becomes slow.
- "Next problem" follows the page of the list that was open. On its last problem it leads back to the list.

## Organization roles (spec 010)

- Who appointed, removed or dissolved is read from the audit log, which keeps about 100,000 entries.
- The list of exams counts people when it is read. Store the number once the list becomes slow.
- Restoring gives back everything that the organization had, but not members who were removed before, and
  the notifications about the end are not taken back.
- "New problem", "New exam" and "New organization" look disabled for people who first have to meet a
  condition; the way to do so is in the explanation. Watch whether newcomers find it.

## Private organizations (spec 013)

- Editors of a contest who are not in its organizations see the names of all of them in its form, also of a
  private one. Leaving a name out would drop that organization when the form is saved.
- A public problem or contest that a private organization shares stays public. If the other organization is
  dissolved later, nothing closes it; turning the setting off and on again does.

## Making a problem step by step (spec 018)

To do at release, in this order:

- Deploy the API first (it creates `problem_solution`, `problem_solution_run` and
  `problem_solution_run_case`), then the web app. The judges need no change: they ask the API for their
  queues, and `judge-run` is the last of them.
- Update the API description that claoj-mcp holds. Gone are `/admin/language-limits` and
  `/admin/language-limit…` (own limits are now `language_limits` of a problem) and `copy_data` of a clone;
  new are `/admin/problem/{code}/solutions…`, `/check` and `/data/examples`; making a problem public can
  answer 409 `not_ready`.

Not done:

- `judge-run` is read last, but a run that has started keeps its judge until it ends, and "run all" starts
  up to six. If setters keep contestants waiting, start the next run of a problem when the last one ends.
- The filter "no confirmed sample" reads every test result of the sample codes (`SampleStates` in
  `claoj/service/solution/solution.go`): about 0.3 s for 2,000 problems. Store the result with the run then.

## Polygon import (spec 019)

To do at release:

- The API changes `judge_problemtestcase.points` to DOUBLE when it starts. Take a backup first; the top of
  [deployment.md](deployment.md) says what to check before going back.
- Update the API description that claoj-mcp holds: `single_tests`, `choose_scoring` and `limits_ok` of the
  preview, `partial`, `time_limit` and `memory_limit` of the import, decimal points of tests.

Not done:

- Problems imported before keep a subtask around every test. There is no tool for them (the user's choice):
  import the package again under another code.
- A testlib checker that gives more points than a test is worth here ends in an internal error. The import
  warns only when the package has no points.
- Points of a single test cannot be typed by hand.

## Select boxes, checker settings and PDF statements (spec 020)

To do at release:

- Update the API description that claoj-mcp holds: `failed_checks` of a problem, `grading_options` of its
  data, and the codes `bad_option`, `tests_not_synced`, `not_pdf` and `pdf_too_large`.
- Try the select boxes on a real iPhone; only WebKit on a computer was tried.

Not done:

- Checkers in Java are not offered: the second use in one judge process ends in an internal error of the
  judge. Interactors of the kinds themis, cms and peg are not offered either: the judge cannot start them.
- Fingerprints without `2:` are still compared the old way (`OldFingerprint` in `claoj/problemdata/state.go`).
  Delete it once every sample code has run again.
- A clone takes `pdf_url` of the problem but not the file in its folder or bucket, so its PDF is not found.

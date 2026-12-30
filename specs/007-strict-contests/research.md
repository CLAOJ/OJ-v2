# Research: Strict Contests and Results After the Contest

## 1. Where the settings live

- **Decision**: a new v2-owned table `contest_mode`, one row per contest that uses a new setting; no row means the defaults.
- **Rationale**: constitution I forbids altering `judge_contest` from code. An own table is created by the API at start, needs no SQL before the release, and existing contests need no change. This replaces the spec's assumption of a reviewed change to stored contest data.
- **Alternatives considered**: columns on `judge_contest` (reviewed SQL, must be applied before the merge); keys in `format_config` (validated per format, not a format matter).

## 2. What belongs to one participation

- **Decision**: a v2-owned table `contest_participation_state`: the strict choice of a virtual run, and when a person left for good.
- **Rationale**: both facts are per participation, and `judge_contestparticipation` is Django's.

## 3. Which contest is active

- **Decision**: `profile.current_contest` stays the single pointer. A contest is active while the pointed-to participation runs (`auth.ParticipationEnd`) and the contest may be viewed; `auth.CurrentLiveParticipation` already says this. Joining does everything (checks, new participation, pointer) in one transaction under the lock on the student's profile that starting an exam takes.
- **Rationale**: one pointer cannot hold two contests, so "at most one" only needs joining to refuse instead of replace. One transaction leaves nothing behind when refused.
- **Consequence**: automatic entry at the start of a contest takes the same lock and does not create a participation for someone who is busy or has left.

## 4. Holding results back

- **Decision**: reuse the exam mechanism: a row in `exam_held_submission` makes the bridge write no result. The row gets `participation_id` (0 for exams) and `releasing_at`. Nothing is computed for a participation until its release, so scoreboard, statistics, lists and marks have nothing to leak.
- **When due**: a virtual run when it ends or is left; anything else when the contest ends. Worked out in Go from the participation, so moving the contest's end moves the release.
- **Claiming**: a replica claims all held rows of one participation by setting `releasing_at` on them (again after 2 minutes), as exams do on the attempt.
- **Outside the participation** (FR-036): a submission by someone who has a live participation, or by a non-staff spectator, to a problem of a running contest with delayed results gets a held row for that participation, without a contest submission.
- **Both an exam and a contest hold it** (left the contest, then sat an exam with the same problem): the row carries both and waits for both.
- **Alternatives considered**: hiding the scoreboard and each list by a condition: many places, one missed place leaks.

## 5. Last submission

- **Decision**: before scoring, `contest_format` reads the mode of the contest. For "last" it finds the newest judged (`D`) contest submission of each problem, and every query of every format is limited to those ids. Penalties and bonuses follow, since earlier attempts are not seen.
- **Rationale**: all recalculations (grading, release, rejudge, delete) go through `UpdateParticipation`, so one place is enough. For other contests the queries stay letter for letter the same.

## 6. Strict limits

- **Decision**: page limits only in the website, by the guard that exams use. Topics, comments, exam links and other people's sources are closed by the server: `auth.AttemptProblemIDs` also returns the problems of an active strict contest. Editorials are closed in every contest already.
- **Lists of submissions** stay as the scoreboard setting has them: they show what the scoreboard shows. Only for exams are other people's rows dropped.

## 7. Client state

- **Decision**: `GET /me/contest` like `GET /me/exam-attempt`: the active contest, its end and the server's time. The page counts down from the difference, asks again every minute, on focus and at the end.

## 8. Changing settings

- **Decision**: `delayed_results` and `counted` are refused (409) once the contest has a submission. `strict` may change at any time.
- Turning off delayed results keeps nothing: `counted` returns to its default.

## 9. Rating

- **Decision**: refused at the endpoint (409) and in the job while a held row of a live participation of the contest exists. Held rows also cover submissions still being judged.

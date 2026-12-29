# Data Model: Strict Contests and Results After the Contest

All tables are v2-owned (`models.V2OwnedModels`) and described in `docs/database.md`.

## contest_mode

| Column | Type | Notes |
|---|---|---|
| contest_id | uint, primary key | `judge_contest.id` |
| strict | bool | keep participants inside (FR-001) |
| delayed_results | bool | results only after the end (FR-024) |
| counted | varchar(4) | `last` or `best`; only means something with `delayed_results` |
| unlisted | bool | left out of lists for whoever has not joined (FR-051) |

No row: not strict, no delay, best (the format's own rule).

## contest_participation_state

| Column | Type | Notes |
|---|---|---|
| participation_id | uint, primary key | `judge_contestparticipation.id` |
| strict | bool | virtual runs only: fixed when the run starts |
| left_at | datetime(6), null | left for good: a strict live participation, or any virtual run |

No row: not strict by itself, not left.

## exam_held_submission (extended)

| Column | Type | Notes |
|---|---|---|
| attempt_id | uint | now 0 when only a contest holds it |
| participation_id | uint, index, default 0 | the contest participation it waits for; 0 for exams |
| releasing_at | datetime(6), null | a replica is releasing it (contests only) |

## Rules

- **Strict** for a participation: live → contest rated or `contest_mode.strict`; virtual → its own `strict`, the student's choice at the start, if the contest is rated or strict; spectating → never.
- **End of a participation**: `auth.ParticipationEnd`, or `left_at` for a virtual run that was left.
- **Results due**: virtual → end of the run; live and spectating → end of the contest.
- **States of a live participation in a strict contest**: active → ended by time, or left (final until the contest ends).

# Nine new hidden achievements

Status: draft for approval, 2026-12-02.

## Why

Hidden badges are the surprises of the achievement system. Today there are
only two (Người tiên phong, Di sản), so "N thành tựu ẩn" shows 1 for nearly
everyone. These nine celebrate memorable moments: a last-minute win, a
first-try solve of a hard problem, a long fight with one problem.

## Goals

- Nine built-in hidden badges, each detectable from data CLAOJ already stores.
- Past events count: history is backfilled once, so earlier moments are
  rewarded too.
- Each badge, once its rule is met, stays met. History does not change, so
  `Recompute` never takes one away, with the exception noted for
  Bách phát bách trúng.

## Non-goals and anti-goals

- No badge that rewards spamming submissions or throwaway accounts (Bền bỉ
  needs an eventual AC; contest badges need rated contests).
- No new tables or columns. Contest formats other than `default` are not
  replayed (no rated contest uses one).
- No levels, except Mừng tuổi (one per anniversary). The others are earned once.

## The badges

All are `hidden: true`, kind `builtin`, and unlevelled except Mừng tuổi. Names: vi / en.
"Live" = `judge_contestparticipation.virtual = 0` and not disqualified.
"Rated contest" = the contest has rows in `judge_rating`. Times are stored in
UTC; "Vietnam time" = UTC+7.

| Key | Name (vi / en) | Rule | Events |
|---|---|---|---|
| `reverse_sweep` | Ngược dòng phút cuối / Reverse Sweep | Rank 1 (`judge_rating.rank = 1`) in a rated `default`-format contest; the participation's last score-raising contest submission was made in the final 60 s of the participant's window; and in the standings replayed just before that submission, someone was ranked strictly above them. | rated, backfill |
| `finishing_blow` | Đòn kết liễu / Finishing Blow | A live participation in a rated contest has a contest submission with result AC made in the final 60 s of the participant's window. | rated, backfill |
| `night_owl` | Cú đêm / Night Owl | An AC submitted between 02:00 and 03:59:59 Vietnam time. | ac, backfill |
| `one_shot` | Bách phát bách trúng / One Shot | On a public, non-org-private problem with `ac_rate < 10` and `user_count >= 20`, the user's first non-CE submission is AC. | ac, backfill |
| `first_to_solve` | Đánh nhanh thắng nhanh / First to Solve | In a rated contest, the user's live participation made the earliest full-points contest submission on a contest problem (earliest by submission date, then id) among all live participations. | rated, backfill |
| `clean_sweep` | Toàn thắng / Clean Sweep | A live participation in a rated contest has full points on every contest problem (score equals the sum of `judge_contestproblem.points`). | rated, backfill |
| `dark_horse` | Ngựa ô / Dark Horse | A rating row whose `rating` is at least 300 above the user's previous rating row (by `last_rated`). A user's first rated contest does not count. | rated, backfill |
| `unyielding` | Bền bỉ / Unyielding | An AC on a problem after at least 50 earlier non-AC submissions on it (the `comeback` query with 50 instead of 10). | ac, backfill |
| `anniversary` | Mừng tuổi / Anniversary | Levelled, `levels(1, 2, …, 10)`. Value = the number of distinct later years in which the user has an AC on the Vietnam-time date with the same month and day as the account's Vietnam-time join date. Each anniversary celebrated with an AC adds a level. | ac, backfill |

### Definitions used above

- **Participant's window end**: `contest.end_time`, or, if the contest has a
  `time_limit`, the earlier of that and `participation.start + time_limit`.
  "Final 60 s" means `end - 60s <= submission.date < end`. Submit time counts,
  not judge time.
- **Standings replay** (`reverse_sweep`), same rules as
  `contest_format/default.go`: for each live participation, using only its
  contest submissions with `date < t` (t = the winner's last score-raising
  submission):
  - score = sum over problems of max points;
  - cumtime = sum, over problems with max points > 0, of
    (latest submission time on that problem - participation start).
  Someone is "above" the winner if their score is higher, or equal with a
  lower cumtime.
- **Score-raising submission**: a contest submission whose points exceed the
  participation's best on that problem before it.

### Archived ACs

AC-driven rules (`night_owl`, `one_shot`, `unyielding`, `anniversary`) ignore
`judge_submission.is_archived = 1` like the other AC rules, and are added to
`countsUserACs` with a `ValueWithArchived` variant, so the restriction
backfill keeps working. Contest rules read contest submissions and are
excluded, like the other rated-contest badges.

## Approach

Only one approach fits the engine: each badge is a new entry in
`builtinRules` whose value function answers "has this ever happened for this
profile?" with one query (0 or 1). The engine already evaluates rules on AC
and on `EventRated` (fired by `jobs/rating.go` after ratings are computed)
and stores or raises levels. Seed adds the catalogue rows.

Rejected: tracking these as they happen (in the judge handler or the rating
job) would need new state and could not backfill history.

**Backfill:** the existing backfill marker is already set, so new rows are not
picked up by `Backfill`. A one-time sweep job (marker of at most 30
characters, e.g. `ach_hidden_set_1_done`) runs `BackfillAchievement` for the
nine keys, without notifications, as the earlier one-offs did. It is removed
after it has run in prod. Contest badges only need rated users; the builder
may limit those to profiles with a `judge_rating` row.

## Join date on the profile

So people know their anniversary, the profile card shows the full join date
instead of month and year: `UserProfilePageContent.tsx` formats
`user.date_joined` with dayjs `'L'` (vi "15/06/2021", en "06/15/2021")
instead of `'MMM YYYY'`. The `Users.joinedOn` message becomes
"Thành viên từ {date}" (vi) and "Member since {date}" (en), so the card reads
"Thành viên từ 15/06/2021".

## Constraints

- Every query must run on MariaDB 10.11 (prod) and SQLite (tests). Date and
  hour functions differ: branch on `db.Dialector.Name()` where needed, or
  compute in Go from a narrow result set.
- MiscConfig keys: at most 30 characters (`TestSweepKeysFitMiscConfig`).
- Icons must be names in `ACHIEVEMENT_ICON_NAMES`
  (`claoj-web/src/components/achievements/icons.ts`); add a lucide icon there
  if none fits.
- Calls of mine, open to correction:
  - Vietnam time, not the user's timezone setting, for Cú đêm and Mừng tuổi,
    so that changing the setting can't take a badge away.
  - Mừng tuổi: a level needs an AC on the anniversary, not just another year
    of membership; 10 levels (the oldest accounts are from 2017).
  - Đòn kết liễu: rated contests only.
  - Bách phát bách trúng: compile errors don't count as a try.
  - Mừng tuổi: a 29 February join date only matches 29 February.
  - Bách phát bách trúng uses the problem's current `ac_rate`, as Dũng sĩ
    vượt ải does, so `Recompute` can remove it if the rate rises above 10%.

## Testing

One test per rule, with a positive and a negative case. At least these:

- `reverse_sweep`: a winner who led all along (no badge), a winner who
  overtook in the final minute (badge), and an overtake at 61 s (no badge).
- `finishing_blow`: an AC at 59 s versus 61 s before a personal window end.
- `dark_horse`: a first contest with a large gain (no badge).
- `anniversary`: ACs on two anniversaries give level 2; two ACs on the same
  anniversary give level 1; an AC on the join day itself gives nothing.
- The one-off backfill grants a historical case and sets its marker.

## Left to the builder

- Exact SQL and query shapes, and English and Vietnamese descriptions in the
  style of the existing catalogue.
- Colours and icons.
- Whether the replay lives in `achievement` or reuses helpers from
  `contest_format`.

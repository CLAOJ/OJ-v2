# Nine Hidden Achievements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add nine built-in hidden badges (Lật kèo, Đòn kết liễu, Cú đêm, Bách phát bách trúng, Đánh nhanh thắng nhanh, Toàn thắng, Ngựa ô, Bền bỉ, Mừng tuổi), backfill history once, and show the full join date on profiles.

**Architecture:** Each badge is one `builtinRules` entry in `claoj/achievement` whose value function asks "has this happened for this profile?" (Mừng tuổi: "how many anniversaries?"). Seed adds the catalogue rows. AC badges fire on `ac`, contest badges on `rated`; all on `backfill`. A one-time sweep job backfills the nine keys, then gets removed after it has run in prod.

**Tech Stack:** Go, Gin, GORM (MariaDB 10.11 in prod, SQLite in tests), Next.js + next-intl, dayjs.

**Spec:** `docs/superpowers/specs/2026-12-02-hidden-achievements-design.md`

## Global Constraints

- Every query runs on MariaDB and SQLite. Date/hour SQL differs: use the dialect helpers from Task 1 (`db.Dialector.Name()` is `"mysql"` or `"sqlite"`).
- "Vietnam time" = UTC+7; DB times are UTC.
- "Live" = `virtual = 0 AND is_disqualified = 0`. "Rated contest" = has `judge_rating` rows.
- "Final 60 s" = `windowEnd - 60s <= submission.date < windowEnd`, where `windowEnd` = `contest.end_time`, or the earlier of that and `participation.start + time_limit` (`time_limit` is microseconds).
- All nine badges: `hidden: true`, kind builtin. Only `anniversary` is levelled: `levels(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)`.
- AC rules skip `judge_submission.is_archived = 1` unless `includeArchived`; their keys are added to `countsUserACs` in `recompute.go`. Contest rules ignore `includeArchived`.
- MiscConfig keys are at most 30 characters.
- Icons must exist in `claoj-web/src/components/achievements/icons.ts` (`ACHIEVEMENT_ICONS`).
- Names (vi / en): `reverse_sweep` Lật kèo / Reverse Sweep; `finishing_blow` Đòn kết liễu / Finishing Blow; `night_owl` Cú đêm / Night Owl; `one_shot` Bách phát bách trúng / One Shot; `first_to_solve` Đánh nhanh thắng nhanh / First to Solve; `clean_sweep` Toàn thắng / Clean Sweep; `dark_horse` Ngựa ô / Dark Horse; `unyielding` Bền bỉ / Unyielding; `anniversary` Mừng tuổi / Anniversary.
- Git: never push; never `git worktree`; commit with `git commit -F - <<'EOF'`; messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; never stage `.superpowers/`, `graphify-out/`, `claoj-web/.impeccable/`, `claoj-web/package-lock.json`.
- Gate on real exit codes: `go test ... > out; rc=$?`.

## Review Focus

1. A submission exactly at `windowEnd` (contest already over) must not count as final-minute; one at `windowEnd - 60s` must.
2. A contest with a personal `time_limit` window: the final minute is the participant's own window, not the contest's end.
3. Spectators (`virtual = -1`) and virtual participants never earn contest badges and never count as "above" in the Lật kèo replay.
4. An AC at 01:59 or 04:00 Vietnam time is not Cú đêm; 02:00 and 03:59 are (UTC 19:00–20:59 the day before).
5. Mừng tuổi counts one level per year even with several ACs on the same anniversary, and nothing for the join day itself.

Tests for each line are in Tasks 1, 3 and 5.

---

### Task 1: Dialect helpers, Cú đêm, Bền bỉ

**Files:**
- Create: `claoj/achievement/rules_hidden.go`
- Create: `claoj/achievement/rules_hidden_test.go`
- Modify: `claoj/achievement/rules.go` (`builtinRules`), `claoj/achievement/seed.go` (catalogue rows), `claoj/achievement/recompute.go` (`countsUserACs`)

**Interfaces:**
- Produces:
  - `func vnHour(db *gorm.DB, col string) string`: SQL for the Vietnam-time hour (0–23) of a UTC datetime column.
  - `func vnDate(db *gorm.DB, col string) string`: SQL for its Vietnam-time date as `'YYYY-MM-DD'` text. SQLite: `strftime('%H'|'%Y-%m-%d', col, '+7 hours')`; MariaDB: `HOUR(...)` / `DATE_FORMAT(DATE_ADD(col, INTERVAL 7 HOUR), '%Y-%m-%d')`.
  - `nightOwlValue`, `unyieldingValue` with the existing value signature `(db, profileID, a, includeArchived) (int, error)`, returning 0 or 1.

- [ ] **Step 1: Write the failing tests** in `rules_hidden_test.go`:
  - `TestRule_NightOwl`: on a public problem, an AC at `2026-12-01 19:00:00 UTC` (02:00 VN) → `valueOf(..., "night_owl") == 1`. For a second user, ACs at `18:59:59 UTC` and `21:00:00 UTC` → 0. A non-AC at 19:30 UTC → 0. An archived AC at 19:30 UTC → 0.
  - `TestRule_Unyielding`: 49 WA then an AC on one problem → 0; 50 WA then an AC → 1 (dates strictly increasing).
  - `TestSeed_HiddenSetRows`: after `Seed`, each of the nine keys exists with `Hidden == true` and `Active == true`. `anniversary` has `Thresholds() == []int{1,2,3,4,5,6,7,8,9,10}`; the others have nil thresholds. (This test drives the catalogue rows for all nine at once; Tasks 2–6 only add rules.)
- [ ] **Step 2: Run** `cd claoj && go test ./achievement/ -run 'NightOwl|Unyielding|HiddenSetRows' -count=1`. Expected: FAIL (unknown keys).
- [ ] **Step 3: Implement.**
  - Add the nine catalogue rows to `catalogue()` in `seed.go`, after `untouched` and before Legacy. Use the names from Global Constraints and short vi/en descriptions in the catalogue's style. `hidden: true`; `levels(1..10)` only for `anniversary`. Pick icons from `ACHIEVEMENT_ICONS`.
  - In `rules_hidden.go`, add the two helpers and two value functions:
    - `unyielding`: the `comebackSQL` shape with `>= 50`.
    - Both apply the `is_archived` filter unless `includeArchived`.
  - Register both in `builtinRules` with events `ac, backfill`.
  - Add both keys to `countsUserACs`.
- [ ] **Step 4: Run** the same command. Expected: PASS. Then run the whole package with `go test ./achievement/ -count=1` and check rc=0 (`TestSeed_*` must still pass).
- [ ] **Step 5: Commit** `feat(achievements): hidden set - catalogue rows, Cú đêm, Bền bỉ`.

### Task 2: Bách phát bách trúng

**Files:** Modify `claoj/achievement/rules_hidden.go`, `rules_hidden_test.go`, `rules.go`, `recompute.go`.

**Interfaces:** Produces `oneShotValue` (value signature, 0/1).

- [ ] **Step 1: Failing test** `TestRule_OneShot`. Problems are made with `mkProblem(t, db, true, false, acRate, userCount)`:
  - Problem `(9.9, 20)`, first submission AC → 1.
  - Same kind of problem, first submission WA then AC → 0.
  - First submission CE (`result "CE"`) then AC → 1.
  - Problem `(10, 20)` first-try AC → 0; problem `(5, 19)` first-try AC → 0.
  - Private problem `(5, 50)` first-try AC → 0.
- [ ] **Step 2: Run** `go test ./achievement/ -run OneShot -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.** The value is 1 if there exists a qualifying problem where the user's earliest non-CE submission (by `date`, then `id`) has `result = 'AC'`.
  - Qualifying problem: public, not org-private, `ac_rate < 10`, `user_count >= 20`.
  - Archived submissions are excluded from "earliest" unless `includeArchived`.
  - Register with events `ac, backfill`; add the key to `countsUserACs`.
- [ ] **Step 4: Run.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(achievements): Bách phát bách trúng`.

### Task 3: Mừng tuổi (levelled)

**Files:** Modify `claoj/achievement/rules_hidden.go`, `rules_hidden_test.go`, `rules.go`, `recompute.go`.

**Interfaces:** Consumes `vnDate` (Task 1). Produces `anniversaryValue` (value signature, 0..n).

- [ ] **Step 1: Failing test** `TestRule_Anniversary`. User joined `2021-06-14 18:00 UTC` (= 15/06/2021 VN; use `joinedAt` from `legacy_test.go`). Expected values:
  - an AC at `2021-06-14 19:00 UTC` (join day) → 0;
  - plus ACs at `2022-06-14 18:30 UTC` and `2022-06-15 03:00 UTC` (both 15/06/2022 VN) → 1;
  - plus an AC at `2024-06-14 20:00 UTC` (15/06/2024 VN) → 2;
  - an AC at `2023-06-15 17:30 UTC` (16/06/2023 VN) changes nothing;
  - after `Check(..., EventAC{...}, false)`, the stored level is 2.
- [ ] **Step 2: Run** `go test ./achievement/ -run Anniversary -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.** Count `DISTINCT SUBSTR(vnDate(js.date),1,4)` over the user's ACs where `SUBSTR(vnDate(js.date),6,5) = SUBSTR(vnDate(au.date_joined),6,5)` and the year part is greater than the join year. Join `judge_profile` → `auth_user`. Apply the archived filter. Register with events `ac, backfill`; add the key to `countsUserACs`.
- [ ] **Step 4: Run.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(achievements): Mừng tuổi, one level per anniversary`.

### Task 4: Contest fixtures, Đòn kết liễu, Toàn thắng, Đánh nhanh thắng nhanh

**Files:**
- Create: `claoj/achievement/rules_contest.go`, `claoj/achievement/rules_contest_test.go`
- Modify: `claoj/achievement/engine_test.go` (`setupAchDB` migrates `&models.ContestProblem{}, &models.ContestSubmission{}`), `rules.go`

**Interfaces:**
- Produces, in `rules_contest.go`:
  - `type ratedPart struct { ParticipationID, ContestID uint; Start, ContestEnd time.Time; TimeLimit *int64; FormatName string; Rank int }`
  - `func ratedParticipations(db *gorm.DB, profileID uint) ([]ratedPart, error)`: the profile's `judge_rating` rows joined to live participations and contests.
  - `func (p ratedPart) windowEnd() time.Time`
  - `func inFinalMinute(at, end time.Time) bool`
  - `finishingBlowValue`, `cleanSweepValue`, `firstToSolveValue` (value signature, 0/1, `includeArchived` ignored)
- Test fixtures, in `rules_contest_test.go`:
  - `mkContest(t, db, end time.Time, timeLimit *int64) models.Contest` (`IsRated: true`, `FormatName: "default"`)
  - `mkContestProblem(t, db, c, points int) models.ContestProblem`
  - `join(t, db, c, profile, start time.Time, virtual int) models.ContestParticipation`
  - `contestSub(t, db, part, cp, points float64, result string, at time.Time) models.ContestSubmission` (also creates the `judge_submission` row)
  - `rate(t, db, part, rank, rating int, at time.Time)`

- [ ] **Step 1: Failing tests:**
  - `TestRule_FinishingBlow`: a contest ending at `E`.
    - An AC at `E-60s` → 1. An AC at `E-61s` → 0. An AC at exactly `E` → 0.
    - A WA at `E-30s` → 0.
    - With `time_limit` = 1 h and start `S` (where `S+1h < E`), an AC at `S+1h-30s` → 1 and an AC at `E-30s` → 0.
    - A virtual participant (`virtual = 1`) with a rating row and an AC at `E-30s` → 0.
  - `TestRule_CleanSweep`: two problems (100 and 50 points). Full points on both → 1. Full on one, 49 on the other → 0.
  - `TestRule_FirstToSolve`:
    - Users A and B. A gets full points at `t+10m`, B at `t+5m` → B 1, A 0.
    - A spectator (`virtual = -1`) with full points at `t+1m` doesn't take it from B.
    - Partial points earlier don't count.
- [ ] **Step 2: Run** `go test ./achievement/ -run 'FinishingBlow|CleanSweep|FirstToSolve' -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - All three rules iterate `ratedParticipations`, run a small query per participation and filter in Go.
  - `firstToSolve`: per contest problem, find the earliest full-points (`cs.points >= cp.points`) contest submission among the contest's live participations, ordered by `date`, then `id`, and check whether it belongs to this participation.
  - Register all three with events `rated, backfill`.
- [ ] **Step 4: Run.** Expected: PASS. Then run the whole package and check rc=0.
- [ ] **Step 5: Commit** `feat(achievements): Đòn kết liễu, Toàn thắng, Đánh nhanh thắng nhanh`.

### Task 5: Ngựa ô and Lật kèo

**Files:** Modify `claoj/achievement/rules_contest.go`, `rules_contest_test.go`, `rules.go`.

**Interfaces:**
- Consumes `ratedParticipations`, `windowEnd`, `inFinalMinute` and the fixtures (Task 4).
- Produces `darkHorseValue`, `reverseSweepValue` (0/1), and `func replayAbove(db *gorm.DB, contestID, winnerPart uint, before time.Time) (bool, error)`.

- [ ] **Step 1: Failing tests:**
  - `TestRule_DarkHorse`:
    - Ratings 1200 → 1500 (+300) → 1.
    - 1200 → 1499 → 0.
    - A first contest at 1800 → 0.
    - The ordering is by `last_rated`, not by id.
  - `TestRule_ReverseSweep`: default-format contest ending at `E`; A and B are live.
    - (a) Overtake: B has 100 points at `E-10m`, A has 50. A gets +100 on a second problem at `E-20s` → A finishes 150, rank 1 → A 1, B 0.
    - (b) Led all along: A at 150 from `E-10m`, plus another score-raising submission at `E-20s` → 0.
    - (c) Overtake at `E-61s` → 0.
    - (d) Tie broken by cumtime: before the last submission, B has the same score as A with a lower cumtime, so B is "above" → 1.
    - (e) A spectator with more points does not make it a comeback → 0 (otherwise as in b).
    - (f) A non-`default` format contest → 0.
- [ ] **Step 2: Run** `go test ./achievement/ -run 'DarkHorse|ReverseSweep' -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - `darkHorse`: compare each rating row with the user's previous row ordered by `last_rated`.
  - `reverseSweep`: for each rated part with `Rank == 1` and `FormatName == "default"`:
    - find the participation's last score-raising contest submission, i.e. its points exceed that participation's best on the problem before it, walking submissions by date;
    - require `inFinalMinute(date, windowEnd)`;
    - then `replayAbove(contestID, part, date)`.
  - `replayAbove`: load all live participations' contest submissions with `date < before`. Score = sum of per-problem max points; cumtime = sum over problems with max > 0 of (latest submission date on the problem - participation start), in seconds, as `contest_format/default.go` does. Return true if some other participation has a higher score, or an equal score and a lower cumtime.
  - Register both with events `rated, backfill`.
- [ ] **Step 4: Run.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(achievements): Ngựa ô and Lật kèo`.

### Task 6: One-time backfill of the nine keys

**Files:** Create `claoj/achievement/hidden_backfill.go` and `hidden_backfill_test.go`; modify `sweep.go` (call it after the backfill-done block) and `sweep_test.go` (key-length list).

**Interfaces:** Produces `const hiddenSetKey = "ach_hidden_set_1_done"` and `func hiddenSetBackfillOnce(db *gorm.DB) error`.

- [ ] **Step 1: Failing test** `TestSweep_HiddenSetBackfillOnce`:
  - Setup: the backfill-done marker is set. A user has 50 WA then an AC, and an AC at 02:00 VN.
  - `Sweep` gives them `unyielding` and `night_owl` rows and creates no achievement notifications (`achievementNotifications == 0`).
  - The marker is `"1"`.
  - A second `Sweep` makes no changes. Delete a row and sweep again: it is not re-created.
  - Add `hiddenSetKey` to `TestSweepKeysFitMiscConfig`.
- [ ] **Step 2: Run** `go test ./achievement/ -run 'HiddenSetBackfill|KeysFit' -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.** Skip if the marker is `"1"`. Otherwise, for each of the nine keys, call `BackfillAchievement(db, id)`, which passes `notify=false`, then set the marker. A comment says to remove it once it has run in prod (as with `specialistRelevelOnce`, removed in 5b4f443).
- [ ] **Step 4: Run**, then the full suite: `go vet ./... ; go test -count=1 ./...`. Both must exit 0.
- [ ] **Step 5: Commit** `feat(achievements): one-time backfill of the hidden set`.

### Task 7: Full join date on the profile

**Files:** Modify `claoj-web/src/app/[locale]/user/[username]/UserProfilePageContent.tsx:322`, `claoj-web/src/i18n/vi.json` and `en.json` (`Users.joinedOn`).

- [ ] **Step 1:** Change the format to `dayjs(user.date_joined).format('L')`. Set `Users.joinedOn` to `"Thành viên từ {date}"` (vi) and `"Member since {date}"` (en).
- [ ] **Step 2: Verify:** in `claoj-web`, run `npx tsc --noEmit`, `npx jest` and `npx eslint` on the touched `.tsx`. All must exit 0. If a jest test asserts the old text, update it to the new one.
- [ ] **Step 3: Commit** `feat(web): profile shows the full join date`.

---

After merging: deploy, then watch the backfill marker `ach_hidden_set_1_done` on prod. Pause Watchtower while it runs, as with the earlier one-offs. Then remove `hiddenSetBackfillOnce` and its test in a follow-up commit.

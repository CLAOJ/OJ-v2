# Research: Exam Library

Facts were checked in the code on 2026-12-29.

## R1. Own tables, not contests or problem groups

**Decision**: new v2-owned tables (see [data-model.md](data-model.md)). Problems keep their group.

**Rationale**: contests need start and end times and feed rankings, ratings, achievements and contribution points. A problem has one group, but may be in several exams.

**Rejected**: hidden contests; parsing `judge_problem.name` on every request; the free-text `source` column.

## R2. Search and filters in Go, not SQL

**Decision**: read all published exams (without notes) with their visible-problem totals, then search, filter, count facets and page in memory, per request. Text is folded with `golang.org/x/text` (already a dependency): decompose, drop accents, `đ` to `d`, lower case, other characters to spaces. Every search word must start a word of the exam's name, category, year or place.

**Rationale**: a library has hundreds of exams, 1,000 at most in SC-008. Facets need several counts over the same rows anyway. SQLite and MariaDB fold accents differently, so SQL would behave differently in tests and production.

**Rejected**: a stored search column (to keep in step on every change of category or province), full-text index (no accent or prefix control), caching in process memory (several replicas).

## R3. Visibility

**Decision**: one query joins `exam_problem` with `judge_problem` under `auth.VisibleProblemFilter(c)` and groups by exam. An exam without a row there does not exist for the viewer. All public handlers go through it. The sitemap uses `models.PublicProblemSQL`.

**Consequence**: "2 of 5 problems available" compares the original number with what the viewer sees, so a hidden problem and a missing one look the same.

## R4. Points stay hidden until asked for

**Decision**: a "Show points" switch on the list and the exam page, off on every visit.

**Rationale**: the problem list and problem page do this on purpose (`ProblemsPageContent.tsx`: "Points hint at difficulty"). FR-017 was adjusted to match.

## R5. Topics come from a second request

**Decision**: `GET /api/exam/{slug}/topics`, called when the reader asks.

**Rationale**: the exam page is rendered on the server. Topics in its data would be in the page source, which FR-019 forbids.

## R6. Exams on a problem page come from their own request

**Decision**: `GET /api/problem/{code}/exams`, called by the browser like `solution/exists`. It answers an empty list while `auth.CurrentLiveContest` contains the problem.

**Rationale**: the problem page's HTML is rendered as a guest and shared between visitors. An exam in it would also reach students in a contest (FR-021). Search engines find exams through the sitemap instead.

## R7. Editorial links

**Decision**: the exam page uses `publicEditorialCondition` and, like `ProblemSolutionExists`, shows none while the viewer is in a contest. Unpublished editorials stay on the problem page only.

## R8. Suggestions

**Decision**: package `claoj/exam`, pure functions, computed on request from problems the editor may see. A name is split at dashes. The part up to the year is the exam; following "Vòng/Bảng/Khối x" parts belong to it; "Ngày/Buổi x" is the day; "Bài/Câu n" gives the order. "Bảng điện tử" is a title, because only one short token may follow "Bảng".

A problem is considered when its name or its problem group matches a known kind of exam. Categories and provinces are guessed from the same folded text; no match leaves them empty.

An addition is recognised when the name key equals that of an existing exam's name or of one of its problems.

**Dismissal**: stored by a hash of the exam name plus the problem ids. A problem that is not among them makes the suggestion open again. Ids rather than their hash, because two editors may see different problems.

**Rejected**: storing suggestions (they go stale with every renamed problem); a language model (not repeatable, and names are regular: 91% matched a crude pattern).

## R9. Old addresses

**Decision**: table `exam_slug` keeps an address that was once public. The detail endpoint answers with the exam and its present slug, and the page redirects permanently. A new exam cannot take an old address of another one.

## R10. Permissions

**Decision**: `judge.edit_exam` and `judge.publish_exam`, seeded at start like the lesson ones. Lessons, restrictions and achievements each have their own copy of the seeding code; the lesson copy moves to `models.SeedPermissions` and exams use it. The other two are left alone.

Starting categories are created together with the permissions, once, so deleted ones do not come back.

## R11. Concurrency

**Decision**: a `version` per exam. A save locks the category row, then the exam row, and answers 409 on an old version, with `lessonTx`, `lockRow` and `refuse` from `admin_lesson.go`. Locking the category stops it being deleted during a save.

## R12. Caching

**Decision**: add `/exams`, `/exams/*`, `/api/exams` and `/api/exam/*` to nginx's shared lists in `scripts/v2-nginx/v2.conf`. The server render is anonymous, and signed-in viewers refetch in the browser. The site works without this change; it only makes guest pages faster.

## R13. Province list

**Decision**: a Go table with a code, a name, former provinces and common short forms (`HCM`, `TPHCM`, `BRVT`). The API sends names, so the web app has no copy.

**Open**: check it against the official resolution before release.

## R14. Main navigation

**Decision**: the header shows only the rows of `judge_navigationbar`, which admins manage (Admin > Navigation), the way the course page was added. Releasing the library includes adding a row "Đề thi" with path `/exams/`. The code adds the English label and the row in the seed data.

**Rejected**: a fixed entry in `Navbar.tsx`, which its own comment rules out.

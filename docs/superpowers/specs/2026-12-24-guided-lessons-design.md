# Guided lessons ("Lộ trình") — design

## Why
Students tell the site owner they feel lost: they do not know how to begin, how
to learn, or in what order to learn topics. Production data (read 2026-12-24;
998 accounts created in the last 365 days, excluding the newest 30) agrees:

| Outcome | Accounts |
|---|---|
| Never submitted | 442 |
| Submitted, solved nothing | 134 |
| Solved 1-5 / 6-20 / more than 20 | 292 / 56 / 74 |

Of the 556 who submitted, 306 did so on one day only, and 54 made their first
submission in "Nhập môn". 147 submitted only in contests. The data shows when
students stop, not why.

## Goals
- A new student always sees one starting point and one next step.
- Every topic follows the same routine: read, solve chosen problems from easy
  to hard, get help when stuck, move on.
- One recommended topic order, with the student's position in it.
- Full lessons live on CLAOJ, written by teachers without Git.

**Watch after launch:** the table above for new cohorts, especially "solved 6 or
more" (130 of 998 today) and one-day-only submitters (306 of 556). No target set.

## Non-goals
- Locking lessons, quizzes, certificates, deadlines, or class assignments.
- Automatic recommendations or a placement test.
- Lesson comments (problems already have them), lesson achievements, a manual
  "skip" or "mark as read".
- English lesson text. The interface is en/vi; lessons are Vietnamese.
- VNOI's most advanced stages (flows, advanced strings).

## Anti-goals
- A path that looks complete but has thin or unchecked lessons.
- Lessons mixed into the blog or its feeds.
- Copied VNOI text, images or code (see Constraints).
- A beginner opening a required problem they cannot access.

## Constraints
- **VNOI wiki is a reference only.** Its repository has no licence and no reuse
  terms were found. Use its topic coverage, write original text, link to it as
  "Đọc thêm". Copying needs VNOI's permission.
- `main` auto-deploys. Tables are new and v2-owned: add the models to
  `models.V2OwnedModels` (AutoMigrated at API start). No Django table changes.
- Topic tags and points are too coarse to generate the path. People choose the
  problems.

## Approaches
1. **Dedicated lessons (chosen by the owner).** Own tables, student pages and
   admin section. Most code, but supports drafts, approval, order and progress.
2. Blog posts plus an ordering page. Less code; lessons must be filtered out of
   the blog and feeds, and posts have no approval step.
3. Markdown files in the repository. Least code; teachers would need Git and
   every typo fix a deploy.

## Decided by the owner
- Full lessons on CLAOJ, not link collections.
- Writing is split by stage: Claude drafts Stages 1-2, CLAOJ's authors write
  Stages 3-6.
- VNOI wiki is the reference. Dedicated lessons is the approach.

Shown to the owner without objection: the stage order, the lesson shape, C++
first with Python in beginner lessons, solve-based progress, stage-by-stage
release, and the edit/publish split.

## The path
Recommended, never locked.

1. **First programs:** using CLAOJ and submitting, input/output, conditions,
   loops, arrays, strings, functions
2. **Basic thinking:** simulation, simple maths, complexity, sorting, counting
3. **Core techniques:** prefix sums, two pointers, binary search, greedy
4. **Search and graphs:** recursion, backtracking, BFS/DFS, shortest paths
5. **Dynamic programming:** basic, knapsack, trees, digits, bitmask
6. **Advanced:** DSU, Fenwick tree, segment tree, LCA

The very first lesson ends with submitting a trivial problem (A+B style).

**Lesson shape** (a writing template, not enforced by code): what it is and when
to use it; worked example; sample code; common mistakes; "Đọc thêm"; practice.
Stage 1-2 code is C++ and Python; later stages need only C++.

## Student experience
**`/learn`** (nav label "Lộ trình" / "Learn"), public, server-rendered:

```
Lộ trình học                                  12/31 bài
[ Tiếp tục: Bài 13 · Hai con trỏ            → ]

✓ Chặng 1 · Chương trình đầu tiên              7/7
▾ Chặng 3 · Kỹ thuật cốt lõi                   1/4
    ✓ Mảng cộng dồn                       3/3 bài tập
    ◐ Hai con trỏ                         1/3 bài tập
    ○ Tìm kiếm nhị phân                   0/3 bài tập
▸ Chặng 4 · Tìm kiếm và đồ thị          Sắp ra mắt
```

- All stages always show, so the topic order is visible from day one. A stage
  with no published lesson says "Sắp ra mắt" and shows its summary, which may
  link to outside reading.
- **`/learn/[slug]`**: lesson text, then required problems, then optional ones,
  each with solved state and an editorial link when a public editorial exists,
  and previous/next lesson links in path order.
- **Home card:** signed-out visitors see "Mới bắt đầu?" linking to `/learn`;
  signed-in users with fewer than 50 solved problems see their next lesson.
  Hidden when nothing is published or the path is finished.
- Signed-out visitors read everything; progress areas invite them to sign in.

**Progress rules**
- Computed on read from submissions using the existing `solvedSubmissionSQL`
  rule. No progress table, so earlier solves count and rejudges stay correct.
- A lesson is complete when every required problem that is currently public is
  solved. Optional problems never affect completion.
- A published lesson left with no public required problem stays readable but is
  left out of totals and "next".
- Next lesson = first incomplete lesson in path order. The lesson page's own
  "next" link is simply the following lesson.

## Authoring
Two new permissions, seeded like `judge.manage_achievements`:

| | `judge.edit_lesson` | `judge.publish_lesson` |
|---|---|---|
| Create drafts, edit any draft, preview | yes | yes |
| Edit, publish or unpublish a live lesson | no | yes |
| Manage stages, reorder, delete | no | yes |

Superusers have both. Others are granted them through the existing Groups page.
Authors need not be staff, so routes go in the `editor` group of `router.go`,
and `AdminShell.tsx` needs a lesson exception (page access and sidebar). Existing
admin problem and user searches refuse them, so the pickers search public
problems and public users instead.

- Admin page: stages with their lessons, reorder controls, draft/live badge.
  Editor: title, slug, summary, stage, credited author, Markdown body (existing
  editor and image upload), preview, and a problem picker (`EntityPicker`) with
  order and required/optional.
- **Publishing requires** title, slug and body; every attached problem must be
  public and not organization-private. Failures name the problem at fault. A
  lesson with no required problem is reading-only: not counted in progress.
- Unpublish returns a lesson to draft, which is how an author revises it.
- Saving over someone else's newer save is rejected with a conflict message,
  so teachers do not lose work.
- A lesson's slug cannot change once it has been published. A stage with
  lessons cannot be deleted. Only drafts can be deleted.

## Data
- `lesson_stage`: id, title, summary, position.
- `lesson`: id, stage_id, slug (unique), title, summary, content, position,
  author_id (nullable `judge_profile.id`), is_public, published_at (first
  publish), version (save conflicts), created_at, updated_at.
- `lesson_problem`: lesson_id, problem_id, position, is_required; unique per
  lesson and problem. Deleting a problem deletes its rows here.

Seed only the two permissions: a publisher creates the six stages in the admin page.

## Code display
Code is not coloured today, and there are two renderers: `Markdown.tsx`
(editorials, flat pages, comments) and `MathRenderer.tsx` (statements, blog
posts, contests, home, print). Lessons use `Markdown.tsx`. Add highlighting there
for language-tagged blocks using the installed `react-syntax-highlighter`, loaded
only when a page has such a block, with a Copy button. Editorials and comments
gain it too; `MathRenderer` is left alone. Untagged blocks must look unchanged. Directly adjacent `cpp` and
`python` blocks become C++/Python tabs **in lessons only**, remembering the
reader's choice.

## Safety and correctness
- Drafts return 404 publicly and never appear in lists, home card, or sitemap.
- Problem titles and links are only returned for problems the viewer may see.
- Responses with personal progress must never enter a shared cache. `/` is HTML that
  signed-in users share, so the home card's next lesson loads in the browser.
- Guest page HTML is cached by nginx for 15 s. Only 200 answers are stored and the
  old copy is served while updating, so after an unpublish (404) guests can keep
  getting the old page for as long as it is visited; it clears after about 10
  minutes without a visit. Fix: `proxy_cache_valid 200 404 15s;`, a launch step
  needing the site owner's decision (see `docs/lessons/README.md`).
- Lessons stay readable during a live contest; problem access keeps today's
  contest rules.
- Lesson pages get titles, descriptions and a sitemap entry.
- Every new route needs an OpenAPI entry (a test enforces it). Images use the
  existing signed-in upload (`/user/markdown/image`), so no upload change.

## Tests
Progress rules (including a required problem made private), next lesson, draft
404 for the public, each permission row above, publish validation, save
conflict; web tests for code tabs and untagged blocks.

## Order of work
1. The feature. The home card stays hidden until the first lesson is published;
   the nav link is a row an admin adds on the existing Navigation page at launch.
2. Stage 1 drafts (about 7 lessons). The owner or a trusted teacher checks and
   publishes them. **This is the launch.**
3. Stage 2 drafts, same check.
4. Stages 3-6 by CLAOJ's authors, released lesson by lesson.

Drafts for 2 and 3 are Markdown files in `docs/lessons/`, each listing proposed
problems from existing public CLAOJ problems; sample code is compiled and run
against those problems' samples. A publisher pastes them into the editor; no
importer. The implementation plan covers step 1; lessons get their own plan.

## Calls made while writing (not discussed with the owner)
- The home card stops at 50 solved problems.
- Only publishers can change a live lesson; authors ask for it to be unpublished.
- Completion needs all required problems; there is no "mark as read" or skip.
- One credited author per lesson. For Claude's drafts, that is the person who
  checked and approved it.
- Unwritten stages show as "Sắp ra mắt" instead of being hidden.
- Colouring covers lessons, editorials and comments, not problem statements.

## Left to the builder
API paths and payloads, component structure, exact copy, reorder control style,
and index choices.

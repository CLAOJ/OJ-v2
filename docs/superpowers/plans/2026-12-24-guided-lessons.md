# Guided Lessons Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the "Lộ trình" learning path to CLAOJ: ordered stages of lessons, solve-based progress, and an authoring area with drafts and publishing.

**Architecture:** Three v2-owned tables hold stages, lessons and practice lists. Go handlers in `claoj/api/v2` serve a public path/lesson API (progress computed from submissions on every read) and permission-gated authoring routes in the `editor` group. Next.js adds `/learn`, `/learn/[slug]`, a home card and `/admin/lessons`.

**Tech Stack:** Go 1.25, gin, GORM (MariaDB in production, SQLite in tests), Next.js, next-intl, TanStack Query, react-markdown, react-syntax-highlighter, Jest.

**Spec:** `docs/superpowers/specs/2026-12-24-guided-lessons-design.md`. This plan covers step 1 of its "Order of work"; writing lessons is a separate plan.

## Global Constraints

- Work in `D:\Coding\CLAOJ\OJ-v2-lessons`, branch `feat/lessons`. Never push: `main` auto-deploys.
- No new dependency. No change to Django-era tables.
- Permissions: `judge.edit_lesson`, `judge.publish_lesson`. Superusers hold both.
- Solved means the existing `solvedSubmissionSQL` (`claoj/api/v2/problem.go`). Never write a second rule.
- "Public problem" here means `is_public = 1 AND is_organization_private = 0`, for every viewer.
- Drafts answer 404 publicly and appear in no public response.
- Interface text goes in both `src/i18n/en.json` and `src/i18n/vi.json`; lesson content is Vietnamese only.
- Vietnamese copy, exact: nav/page `Lộ trình`, `Lộ trình học`; unwritten stage `Sắp ra mắt`; `Tiếp tục`; guest card `Mới bắt đầu?`; optional problem `Không bắt buộc`.
- Every mounted `/api/` route needs an entry in `docs/openapi/openapi.yaml` (`TestOpenAPIMatchesRoutes`). Copy the shape of `/api/admin/streak-freezes`.
- SQLite tests need cgo, which this Windows host lacks. Run Go through Docker from Git Bash; this is written `GT` below:
  ```bash
  GT() { MSYS_NO_PATHCONV=1 docker run --rm -v "D:/Coding/CLAOJ/OJ-v2-lessons:/src" -v claoj-lessons-gomod:/go/pkg/mod -v claoj-lessons-gobuild:/root/.cache/go-build -w /src/claoj golang:1.25 "$@"; }
  ```
- Web commands run in `claoj-web/`. Run `npm ci` there once before Task 4.
- Run independent suites at the same time (Go and web), not one after the other.

## Review Focus

- A required problem is made private or deleted after publishing: the student's progress and "next" must not get stuck on it. (Tasks 1, 2)
- An author's Markdown has an unclosed code fence, or a fence inside a list: the lesson still shows all its text. (Task 5)
- Two publishers work at once and one reorders from an old page: nothing is lost, and they are told to reload. (Task 3)
- Saving fails (session expired, network, conflict): the text the author typed stays in the form. (Task 7)
- An author types a Vietnamese title such as "Đồ thị cơ bản": the suggested slug is valid (`do-thi-co-ban`). (Task 7)

## File Structure

| File | Responsibility |
|---|---|
| `claoj/models/lesson.go` | The three models |
| `claoj/lesson/seed.go` | Seeds the two permissions |
| `claoj/api/v2/lesson.go` | Public path and lesson, progress rules |
| `claoj/api/v2/admin_lesson.go` | Stages, lessons, order, publishing |
| `claoj-web/src/lib/lessons.ts` | Types, public and admin API clients, `slugify` |
| `claoj-web/src/lib/lessonMarkdown.ts` | Finds C++/Python pairs in Markdown |
| `claoj-web/src/components/common/CodeBlock.tsx`, `HighlightedCode.tsx` | Coloured code with a Copy button |
| `claoj-web/src/components/lessons/` | `LessonContent`, `CodeTabs`, `LearnCard` |
| `claoj-web/src/app/[locale]/learn/` | Student pages |
| `claoj-web/src/app/[locale]/admin/lessons/`, `components/admin/LessonForm.tsx` | Authoring pages |

---

### Task 1: Tables, permissions and problem deletion

**Files:**
- Create: `claoj/models/lesson.go`, `claoj/lesson/seed.go`
- Modify: `claoj/models/v2_owned.go`, `claoj/main.go` (after `restriction.SeedPermission`), `claoj/service/problem/problem_service.go` (`DeleteProblem` transaction, near line 624), `docs/database.md` (section 3.8)
- Test: `claoj/lesson/seed_test.go`, `claoj/api/v2/admin_problem_delete_test.go`

**Interfaces:**
- Produces:
  ```go
  type LessonStage struct { ID uint; Title string /*size 100*/; Summary string /*text*/; Position int } // lesson_stage
  type Lesson struct {                      // table lesson
      ID, StageID uint
      Slug string                           // size 100, unique index
      Title string                          // size 150
      Summary string                        // size 300
      Content string                        // longtext
      Position int
      AuthorID *uint                        // judge_profile.id
      IsPublic bool
      PublishedAt *time.Time                // first publish; never cleared
      Version int                           // default 1, +1 per content save
      CreatedAt, UpdatedAt time.Time
  }
  type LessonProblem struct { ID, LessonID, ProblemID uint; Position int; IsRequired bool } // lesson_problem, unique (lesson_id, problem_id)
  func lesson.SeedPermissions(db *gorm.DB) error
  ```

- [ ] **Step 1: Write the failing tests**
  - `TestSeedPermissions_Idempotent`: run twice on SQLite; assert exactly one `auth_permission` each for `edit_lesson` ("Can write lessons") and `publish_lesson` ("Can publish lessons"), both on content type `judge`/`lesson`.
  - In `admin_problem_delete_test.go`, add `&models.LessonProblem{}` to `setupProblemDeleteDB`, one row to `seedProblemDependents`, and `lesson_problem` to the existing "nothing left behind" assertion.
- [ ] **Step 2:** `GT go test ./lesson ./api/v2 -run 'SeedPermissions|ProblemDelete'` — expected: FAIL, undefined `LessonProblem`.
- [ ] **Step 3: Implement.** Follow `achievement/seed.go` `seedPermission`. Add the models to `V2OwnedModels`. A seed error at start is `log.Fatalf`, like its neighbours. In `DeleteProblem`, delete `lesson_problem` rows by `problem_id`. Any other test database that calls `DeleteProblem` also needs the table (`grep -rn 'DeleteProblem(' claoj`).
- [ ] **Step 4:** `GT go test ./lesson ./models ./service/problem ./api/v2/...` — expected: `ok` for each.
- [ ] **Step 5: Commit** `feat(lessons): tables, permissions and problem deletion`

### Task 2: Public path, lesson page data and progress

**Files:**
- Create: `claoj/api/v2/lesson.go`
- Modify: `claoj/api/router.go` (beside `/blogs`, and beside the sitemaps), `claoj/api/v2/sitemap.go`, `docs/openapi/openapi.yaml`
- Test: `claoj/api/v2/lesson_test.go`, `claoj/api/v2/sitemap_test.go`

**Interfaces:**
- Consumes: Task 1 models, `solvedSubmissionSQL`, `publicEditorialCondition`, `auth.CurrentProfileID`.
- Produces: `v2.LessonPath`, `v2.LessonDetail`, `v2.SitemapLessons`, and this JSON:
  ```
  GET /api/lessons
  { "stages": [{ "id", "title", "summary",
        "lessons": [{ "slug","title","summary","number","required_total","required_solved","is_complete" }] }],
    "total", "completed", "solved_count", "next": { "slug","title","number" } | null }
  GET /api/lesson/:slug
  { "slug","title","summary","content","number","is_complete","updated_at","author": string|null,
    "stage": { "id","title" },
    "problems": [{ "code","name","points","is_required","is_solved","has_editorial" }],
    "prev": { "slug","title" } | null, "next": { "slug","title" } | null }
  ```
  `number` counts published lessons in path order (stage position, then lesson position, ties by id), from 1. `solved_count` is the viewer's distinct solved problems, 0 for guests.

- [ ] **Step 1: Write the failing tests** with a `setupLessonDB(t)` fixture: two stages; stage 1 has published `a` (required p1, p2; optional p3) and draft `d`; stage 2 has published `b` (required p4); a third stage has no lessons.
  - `TestLessonPath_Guest`: 3 stages returned, `d` absent, `total == 2`, `completed == 0`, `next.slug == "a"`, `next.number == 1`.
  - `TestLessonPath_Progress`: p1 solved gives `a.required_solved == 1`, not complete. p1 and p2 solved gives complete with p3 unsolved, and `next.slug == "b"`. All solved gives `next == nil`.
  - `TestLessonPath_OnlyFullSolvesCount`: an AC with `case_points < case_total` and an archived AC both leave `required_solved == 0`.
  - `TestLessonPath_RequiredProblemHidden`: with p1 solved, making p2 private completes `a`. With both p1 and p2 private, `total == 1`, `next.slug == "b"`, and `a` is still listed with `required_total == 0`.
  - `TestLessonDetail`: `d` and an unknown slug give 404, also for a superuser; organization-private problems are absent for a superuser too; `a.prev == nil`, `a.next.slug == "b"`; problems come in `position` order; `has_editorial` is false for an unpublished editorial.
  - `TestSitemapLessons`: contains `/learn/a`, not `/learn/d`; the index lists `sitemap-lessons.xml`; the static sitemap contains `/learn`.
- [ ] **Step 2:** `GT go test ./api/v2 -run 'Lesson'` — expected: FAIL, undefined `LessonPath`.
- [ ] **Step 3: Implement.** Use a fixed number of queries: stages, published lessons without `content`, their public problems by join, the viewer's solved ids. A lesson counts in `total`, `completed` and `next` only when `required_total > 0`. The author name is a LEFT JOIN, so a deleted account gives null. Database errors answer 500, never an empty path.
- [ ] **Step 4:** Add both routes, the sitemap route and their OpenAPI entries.
- [ ] **Step 5:** `GT go test ./api ./api/v2 -run 'Lesson|Sitemap|OpenAPI'` — expected: `ok` twice.
- [ ] **Step 6: Commit** `feat(lessons): public learning path with solve-based progress`

### Task 3: Authoring API

**Files:**
- Create: `claoj/api/v2/admin_lesson.go`
- Modify: `claoj/api/router.go` (`editor` group), `docs/openapi/openapi.yaml`
- Test: `claoj/api/v2/admin_lesson_test.go`, `claoj/api/router_lesson_test.go`

**Interfaces:**
- Consumes: Task 1 models.
- Produces (E = either permission through `auth.RequireAnyPerm`, P = `judge.publish_lesson`):

  | Route | Gate | Body / result |
  |---|---|---|
  | `GET /api/admin/lessons` | E | `{stages:[{id,title,summary,lessons:[{id,slug,title,is_public,author,problem_count,updated_at}]}]}`, drafts included |
  | `GET /api/admin/lesson/:id` | E | body fields below, plus `id,is_public,published_at,version,author:{id,username}\|null`, and `code,name` on each problem |
  | `POST /api/admin/lessons` | E | body below; 201 `{id}`; always a draft, last in its stage |
  | `PATCH /api/admin/lesson/:id` | E; P if live | full body below plus `version`; 200 `{version}` |
  | `POST /api/admin/lesson/:id/publish`, `/unpublish` | P | 200 |
  | `DELETE /api/admin/lesson/:id` | P | drafts only, otherwise 409 |
  | `POST /api/admin/lesson-stages`, `PATCH`/`DELETE /api/admin/lesson-stage/:id` | P | `{title,summary}`; deleting a stage with lessons gives 409 |
  | `PUT /api/admin/lesson-order` | P | `{stages:[{id,lessons:[id…]}]}`, the whole order; also moves lessons between stages |

  Lesson body: `{stage_id, slug, title, summary, content, author_id, problems:[{problem_id,is_required}]}`. Array order is practice order. A null `author_id` on create means the caller.

- [ ] **Step 1: Write the failing handler tests**
  - Create: slugs `Đồ thị`, `a b`, `-a` give 400; a duplicate slug gives 409; an unknown stage, an unknown problem or the same problem twice gives 400; a private problem is accepted in a draft.
  - Save: a stale `version` gives 409 and leaves the stored content unchanged; success returns `version + 1`; changing the slug works before the first publish and gives 400 after it, even once unpublished.
  - Live lesson: `edit_lesson` alone gives 403 on PATCH; `publish_lesson` gives 200; a publisher's save that breaks a publish rule gives 400 and changes nothing.
  - Publish: empty content, no required problem, or a private or organization-private problem (required or optional) gives 400, and the message contains the offending problem's code; success sets `published_at` once, and republishing keeps the first value.
  - Delete: a live lesson gives 409; a draft delete also removes its `lesson_problem` rows.
  - Order: a payload missing one existing lesson, or listing one twice, gives 409 and changes no position; a valid one moves a lesson to another stage.
- [ ] **Step 2: Write the failing router test** `TestLessonRoutes_Permissions` (pattern: `TestProblemEditorRoutes_NonStaffWithPerm`): a non-staff user with only `edit_lesson` reaches list and create, and gets 403 on publish, delete, stages and order; a user with neither permission gets 403 on all of them; a write without the CSRF token is refused.
- [ ] **Step 3:** `GT go test ./api ./api/v2 -run 'Lesson'` — expected: FAIL.
- [ ] **Step 4: Implement.** Slug rule `^[a-z0-9]+(-[a-z0-9]+)*$`, at most 100 characters. Trim titles; enforce the column sizes with 400s. Save with `UPDATE … WHERE id = ? AND version = ?` and treat zero rows as the conflict, in one transaction with the problem list. Publish and live saves share one `lessonPublishProblem(tx, lesson, problems) (message string, err error)`. User-facing refusals use `apiUserError`.
- [ ] **Step 5:** Add the routes and OpenAPI entries with `x-required-permission`.
- [ ] **Step 6:** `GT go test ./api ./api/v2` — expected: `ok` twice.
- [ ] **Step 7: Commit** `feat(lessons): authoring API with drafts and publishing`

### Task 4: Coloured code blocks

**Files:**
- Create: `claoj-web/src/components/common/CodeBlock.tsx`, `claoj-web/src/components/common/HighlightedCode.tsx`
- Modify: `claoj-web/src/components/common/Markdown.tsx` (add a `pre` override to `components`)
- Test: `claoj-web/src/__tests__/components/CodeBlock.test.tsx`

**Interfaces:**
- Produces: `CodeBlock({ children })`, a drop-in for react-markdown's `pre`; `HighlightedCode({ code, language })`, default export.

- [ ] **Step 1: Write the failing tests** (Jest cannot load react-markdown, so test `CodeBlock` directly and mock `HighlightedCode`):
  - `<CodeBlock><code>1 2</code></CodeBlock>` renders exactly `<pre><code>1 2</code></pre>`, with no button.
  - `<code className="language-cpp">` passes language `cpp` and the code without its trailing newline to `HighlightedCode`, and shows a Copy button that copies that code.
  - `language-foo` (unknown) renders the plain `pre`.
- [ ] **Step 2:** `npx jest CodeBlock` — expected: FAIL, module not found.
- [ ] **Step 3: Implement.** Load `HighlightedCode` with `next/dynamic`, `ssr: false`, showing the plain `pre` while loading, so server HTML keeps the code. Use `PrismLight` registering only cpp, c, python, java and pascal, with aliases `c++` and `py`, and the `vscDarkPlus` style like `SubmissionSource`. Reuse the existing `Common.copy` and `Common.copied` text. Leave `MathRenderer.tsx` alone.
- [ ] **Step 4:** `npx jest CodeBlock` and, in parallel, `npx tsc --noEmit` and `npm run lint` — expected: all pass.
- [ ] **Step 5: Commit** `feat(web): colour tagged code in editorials and comments`

### Task 5: Student pages

**Files:**
- Create: `claoj-web/src/lib/lessons.ts`, `claoj-web/src/lib/lessonMarkdown.ts`, `claoj-web/src/components/lessons/LessonContent.tsx`, `claoj-web/src/components/lessons/CodeTabs.tsx`, `claoj-web/src/app/[locale]/learn/page.tsx`, `learn/LearnPageContent.tsx`, `learn/[slug]/page.tsx`, `learn/[slug]/LessonPageContent.tsx`
- Modify: `claoj-web/src/i18n/en.json`, `vi.json` (namespace `Learn`; `SEO.learn`, `SEO.lesson`; `Navbar.dbLabels["Lộ trình"]` = `Learn` / `Lộ trình`)
- Test: `claoj-web/src/__tests__/lib/lessonMarkdown.test.ts`, `claoj-web/src/__tests__/app/learn.test.tsx`

**Interfaces:**
- Consumes: Task 2 JSON, Task 4 `HighlightedCode` and `Markdown`.
- Produces:
  ```ts
  // lessons.ts
  export interface LearnPath; export interface LessonDetail;   // exactly the Task 2 JSON
  export const lessonApi: { path(): …; detail(slug: string): … };
  // lessonMarkdown.ts
  export type LessonSegment = { kind: 'md'; text: string } | { kind: 'tabs'; cpp: string; python: string };
  export function splitLessonMarkdown(source: string): LessonSegment[];
  // components
  LessonContent({ content }: { content: string })
  ```

- [ ] **Step 1: Write the failing `splitLessonMarkdown` tests**
  - A `cpp` fence followed by only blank lines and a `python` fence gives one `tabs` segment; python first gives the same.
  - Text between them, two `cpp` fences, or a single fence stays `md`.
  - An unclosed fence, an indented fence (inside a list), and a longer fence that contains a triple-backtick `python` line all come back whole as one `md` segment equal to the source.
  - CRLF input gives the same result as LF.
- [ ] **Step 2: Write the failing page tests** (mock `LessonContent`)
  - Path: shows `12/31` style totals, the continue link to `/learn/{next.slug}`, and "Sắp ra mắt" on a stage with no lessons; a guest sees a sign-in prompt instead of totals; `next == null` with `total > 0` shows a finished message; an empty path shows an empty state.
  - Lesson: required problems come before the optional ones, solved ones carry a text label as well as an icon, and the editorial link shows only with `has_editorial`.
- [ ] **Step 3:** `npx jest lessonMarkdown learn` — expected: FAIL.
- [ ] **Step 4: Implement the library and components.** A fence counts only when it starts in column 0, and it closes with the same character repeated at least as many times. `CodeTabs` is an accessible tablist, C++ first, that remembers the choice in `localStorage` key `claoj-lesson-lang` and still works when storage is blocked.
- [ ] **Step 5: Implement the pages.** Follow `problem/[code]/editorial/page.tsx`: anonymous `fetchPublic` on the server, `notFoundForGuest`, metadata from `pageMetadata` (lesson title and summary). Signed-in viewers refetch in the browser for progress. An API failure shows an error with retry, never "no lessons".
- [ ] **Step 6:** In parallel: `npx jest lessonMarkdown learn`, `npx tsc --noEmit`, `npm run lint`, `npm run i18n:check`, `npm run i18n:usage`, `npm run ui:check` — expected: all pass.
- [ ] **Step 7: Commit** `feat(web): learning path and lesson pages`

### Task 6: Home card

**Files:**
- Create: `claoj-web/src/components/lessons/LearnCard.tsx`
- Modify: `claoj-web/src/app/[locale]/HomePageContent.tsx` (after `AdminWelcomeBanner`)
- Test: `claoj-web/src/__tests__/components/LearnCard.test.tsx`

**Interfaces:**
- Consumes: `lessonApi.path()`, `useAuth()` (`user`, `loading`).

- [ ] **Step 1: Write the failing tests**
  - Guest with `total > 0`: "Mới bắt đầu?" linking to `/learn`.
  - Signed in, `solved_count` 49: links to `/learn/{next.slug}`. At 50: renders nothing.
  - Renders nothing when `total == 0`, when `next == null`, while auth is loading, and when the request fails.
- [ ] **Step 2:** `npx jest LearnCard` — expected: FAIL.
- [ ] **Step 3: Implement.** Fetch in the browser only: `/` is HTML that signed-in users share. Use a query key that includes the user id.
- [ ] **Step 4:** `npx jest LearnCard`, `npx tsc --noEmit`, `npm run lint` in parallel — expected: all pass.
- [ ] **Step 5: Commit** `feat(web): point new students to the learning path`

### Task 7: Authoring pages

**Files:**
- Create: `claoj-web/src/app/[locale]/admin/lessons/page.tsx`, `admin/lessons/create/page.tsx`, `admin/lessons/[id]/edit/page.tsx`, `claoj-web/src/components/admin/LessonForm.tsx`
- Modify: `claoj-web/src/lib/lessons.ts`, `claoj-web/src/lib/publicSearch.ts`, `claoj-web/src/components/common/MarkdownEditor.tsx`, `claoj-web/src/app/[locale]/admin/AdminShell.tsx`, `src/i18n/en.json`, `vi.json` (`Admin.lessons`, `Admin.nav.lessons`)
- Test: `claoj-web/src/__tests__/lib/lessons.test.ts`, `claoj-web/src/__tests__/app/adminLessons.test.tsx`, `claoj-web/__tests__/components/AdminShell.test.tsx`

**Interfaces:**
- Consumes: Task 3 routes, `EntityPicker`, `searchPublicUsers`, `LessonContent`, `hasPerm`.
- Produces: `adminLessonApi` (one method per Task 3 route); `slugify(title: string): string`; `searchPublicProblems(term): Promise<EntityOption[]>` over `GET /problems`; `MarkdownEditor` prop `renderPreview?: (value: string) => React.ReactNode`, whose default is today's preview.

- [ ] **Step 1: Write the failing tests**
  - `slugify('Đồ thị cơ bản') === 'do-thi-co-ban'`; `slugify('  C++ & Python!  ') === 'c-python'`.
  - Shell: a non-staff user with only `judge.edit_lesson` sees `/admin/lessons` and its sidebar link, and is redirected from `/admin/users`.
  - List: a user without `judge.publish_lesson` sees no publish, delete, stage or reorder controls, and a live lesson has no Edit link for them.
  - Form: when saving is rejected with 409 or a network error, the typed content is still there and the server's message shows; the slug follows the title until the author edits it, and is read-only once `published_at` is set.
- [ ] **Step 2:** `npx jest lessons adminLessons AdminShell` — expected: FAIL.
- [ ] **Step 3: Implement.** Reorder with up/down buttons and a "move to stage" select, sending the whole order; after a 409, reload the list. Confirm unpublish and delete with the existing `useConfirm`. Warn before leaving with unsaved changes (`beforeunload`). Add the nav item to the `content` group with `perm: 'judge.edit_lesson'`, and to the non-staff sidebar; holders of only `judge.publish_lesson` must see it in both places too.
- [ ] **Step 4:** In parallel: `npx jest lessons adminLessons AdminShell`, `npx tsc --noEmit`, `npm run lint`, `npm run i18n:check`, `npm run i18n:usage`, `npm run ui:check` — expected: all pass.
- [ ] **Step 5: Commit** `feat(admin): write, order and publish lessons`

### Task 8: Whole-feature check and launch notes

**Files:**
- Create: `docs/lessons/README.md`
- Modify: `docs/follow-ups.md` only if something is left open

- [ ] **Step 1: Write `docs/lessons/README.md`** (under a page): the lesson template from the spec; the rule that VNOI text, images and code are not copied without permission; how to grant the two permissions on the Groups page; and the launch steps below.
- [ ] **Step 2: Run everything CI runs, at the same time:** `GT sh -c "go vet ./... && go list ./... | grep -v /integration | xargs go test"`; `npm test -- --ci`; `npm run lint`; `npm run build`. Expected: all pass.
- [ ] **Step 3: Try it in a browser** against a local stack (`docs/development.md`): create a stage and a lesson with a C++/Python pair and two problems, publish it, solve both, and see it complete on `/learn`. Check a phone width and the dark theme. Check on MariaDB, not SQLite, that a second API start leaves the three tables unchanged.
- [ ] **Step 4: Commit** `docs(lessons): authoring and launch guide`

**Launch (the owner does this, after the first stage is written and checked):** merge to `main`; create the six stages; grant the permissions; publish Stage 1; then add a row on Admin → Navigation with key `learn`, label `Lộ trình`, path `/learn`, regex `^/learn`.

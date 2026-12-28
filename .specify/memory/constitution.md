# CLAOJ v2 Constitution

CLAOJ is a live online judge for students, mostly in Vietnam. It inherited its database, users
and submissions from a retired Django site. These rules protect that data, the fairness of
contests and the people who use the site.

## Core Principles

### I. The Production Schema Is Not Ours to Guess

- Code MUST NOT create or alter a Django-era table (`auth_*`, `django_*`, and `judge_*` tables
  mirrored from v1). Such a change goes into reviewed, re-runnable SQL in `scripts/`.
- A new v2 table MUST be a model listed in `models.V2OwnedModels`, and MUST be described in
  `docs/database.md`.
- A model MUST declare every `NOT NULL` column that has no database default.
- Only `claoj/cmd/dev-seed` may AutoMigrate Django-era models, and only into the local
  `claoj_dev` database.

**Rationale**: production holds years of real submissions, and Django kept its defaults in
Python. A model that omits a column passes on SQLite and breaks every insert on MariaDB.

### II. Two User Ids, Never Mixed

- `judge_*` columns that point at a user hold `judge_profile.id`. Handlers MUST resolve it with
  `auth.CurrentProfileID(c)`.
- A new table MUST state which id it stores, in a comment on the model.
- Tests that touch users MUST use different values for the two ids.

**Rationale**: both ids are plain integers. Mixing them raises no error; it silently credits
work to another person.

### III. The Server Decides Access

- Every permission check MUST run in the Go API, with Django permission codenames. Hiding a
  button is not a check.
- Problem, contest, editorial and submission visibility MUST go through the existing helpers in
  `claoj/auth`, in lists, feeds, search and counts as well as on detail pages.
- What a viewer may not know about (drafts, hidden problems, private contests) MUST answer 404
  and MUST NOT appear in any other response.
- Cookie-authenticated mutations MUST pass the CSRF middleware. Secrets MUST NOT be committed
  or logged.

**Rationale**: a leaked problem or test case ruins a contest and cannot be taken back.

### IV. One Rule, One Place

- What counts as solved, points, ratings, streaks and visibility each have one implementation.
  New code MUST call it, not write a second version.
- A plan MUST name the existing code it reuses, and MUST justify each new dependency, service
  or abstraction.
- Derived numbers MUST be recomputable from submissions.

**Rationale**: when two copies of a rule disagree, users see two different scores.

### V. Tests Show the Behaviour

- Each behaviour change MUST come with a test, and each bug fix with a test that fails without
  the fix.
- `go vet ./...`, `go test ./...` and `npm test` MUST pass before merging.
- A change to models or raw SQL MUST also be run against MariaDB, because SQLite accepts
  queries that MariaDB rejects. The local stack in `docs/local-testing.md` provides one.
- A change to submitting or grading MUST be tried with a real judge.
- Reports MUST say what was not tested.

**Rationale**: unit tests use SQLite, while production is MariaDB in strict mode.

### VI. The API Contract Is Written Down

- Every mounted `/api/` route MUST be in `docs/openapi/openapi.yaml`
  (`TestOpenAPIMatchesRoutes` enforces it).
- Existing response shapes MUST stay as they are: list envelopes differ by endpoint, and
  clients depend on them. A breaking change needs a plan for `claoj-web` and
  [claoj-mcp](https://github.com/CLAOJ/claoj-mcp), which holds a copy of the spec.
- Public URLs inherited from v1 MUST keep working or redirect.

**Rationale**: search engines, `claoj-mcp` and "Sign in with CLAOJ" sites rely on them, and
this repository's tests do not cover those clients.

### VII. Two Languages, Phones First

- Every string users see MUST be in both `src/i18n/en.json` and `src/i18n/vi.json`, in natural
  Vietnamese. `npm run i18n:check` MUST pass.
- Pages MUST work on a phone: form controls use 16px text and touch targets are at least 40px
  below 640px. Desktop layout changes only when the spec says so.
- Styles MUST use the theme tokens and work in light and dark. A change MUST NOT add hits to
  `npm run ui:check`.
- Screens MUST handle loading, empty and failed states, and MUST keep what the user typed when
  a save fails.

**Rationale**: many students have only a phone, and most read Vietnamese.

## Technical Constraints

- **API**: Go 1.25, Gin, GORM, asynq. **Web**: Next.js App Router, React, Tailwind, next-intl.
  **Data**: MariaDB and Redis. Replacing one of these requires an amendment.
- **Several API replicas may run.** Sessions, queues and other shared state MUST live in Redis
  or MariaDB, never in process memory. Background loops MUST be safe to run twice.
- **Judges pull work** from Redis and post results to `/internal/judge/event`. The backend MUST
  NOT dial a judge, and `/internal/` MUST NOT be exposed publicly.
- **Browsers use one origin**: they call `/api` on the web origin.
- **Public pages are cached** by nginx (`scripts/v2-nginx/v2.conf`). Before adding a page or
  endpoint to a cached list, show that its output holds nothing about the viewer.

## Workflow and Quality Gates

1. **Specify, plan, build.** A feature starts with a spec that covers permissions, both
   languages, phones and failure cases. Small fixes need no spec. Spec Kit features live in
   `specs/`; `docs/superpowers/` holds the earlier ones.
2. **Constitution Check.** Each plan answers every principle with "complies", "not applicable"
   or a justified exception under Complexity Tracking.
3. **Verify** with `scripts/dev.sh test`, and open changed pages in the local stack.
4. **Review.** Someone, or an agent, that did not write the change reviews it before merging.
5. **Merging to `main` deploys.** CI publishes `:latest` and the server picks it up by itself.
   Agents MUST NOT push or merge unless asked. SQL that a release needs MUST be applied before
   the merge.
6. **Commits** follow Conventional Commits (`feat(lessons): …`). Work that is put off goes to
   `docs/follow-ups.md` with the file and the reason.

## Governance

- This constitution takes precedence over other practices in the repository. Where a document
  disagrees with it, fix one of them in the same change.
- **Amendments** are made in a pull request that gives the reason and updates affected documents
  and open plans. A maintainer approves it.
- **Versions**: MAJOR removes or redefines a principle, MINOR adds a principle or section, PATCH
  only clarifies.
- **Compliance**: reviewers check changes against the principles. An exception is written in the
  plan with the simpler option that was rejected; an unexplained one blocks the merge.
- Day-to-day guidance is in `README.md`, `docs/development.md` and `docs/local-testing.md`.

**Version**: 1.0.0 | **Ratified**: 2026-12-28 | **Last Amended**: 2026-12-28

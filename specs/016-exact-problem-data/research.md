# Research: Problem Numbers and Tests Are Kept Exactly

## 1. Saving only changes (FR-001)

- **Decision**: the form keeps the values it was opened with, replaces them after each successful save, and sends the fields that differ. Lists of ids are compared without order.
- **Rationale**: PATCH already leaves missing fields alone. Comparing with the newest data from the server instead would be wrong: the page refetches in the background, so a colleague's change would look like a change by this setter and be undone.
- **Alternatives**: the form library's "dirty" marks miss fields set by code and mark a value that was changed and changed back; a version number with a refusal on conflict needs a column and a screen to resolve conflicts.

## 2. Exact numbers (FR-002)

- **Decision**: memory is shown as KB / 1024 without rounding, 0 is no longer replaced by a default, and number fields take any step. In the API, `points` of a new problem becomes a pointer, so 0 is told apart from missing.
- **Rationale**: dividing by 1024 is exact in floating point, so the way back gives the same KB.

## 3. Limits (FR-004, FR-005)

- **Decision**: `CheckTimeLimit`, `CheckMemoryLimit` and a check of points in `service/problem`. Creating checks all three; updating checks a value only when it differs from the stored one. Language limits call the same two.
- **Rationale**: staff, organizations, suggestions and the Polygon import all go through `CreateProblem`/`UpdateProblem`. Clients that resend an old stored value are not blocked.
- **Alternatives**: binding tags on each request body repeat the rule five times; a CHECK in the database breaks old rows.
- Cloning copies the row directly and keeps old values, as the spec says.

## 4. No test left (FR-008 to FR-010)

- **Found**: with no rows, `syncJudgeData` returns without writing, so the judges keep the old tests.
- **Decision**: after a deletion that leaves none, `problemdata.Clear` writes an empty test list to init.yml, drops its archive entry and removes the archive the site made. An archive from the old site stays on disk, unused.
- **Not** on every sync without rows: problems from the old site can have judge files and no rows, and a change of their checker must not empty them.
- **Submitting**: `problemdata.HasTests` reads init.yml. Counting rows would refuse those old problems. Without a data folder or with an unreadable file the answer is "yes", and the judge decides as today.
- The check stands after access, ban, pending, language and restriction checks and before anything is stored.

## 5. Deleting subtasks (FR-011, FR-012)

- **Decision**: the server works out the range of rows that go together, renumbers `batch_dependencies` of later subtasks and deletes in one transaction; then it removes files no remaining row uses.
- **Rationale**: dependencies name subtasks by position, so a deletion silently changes what the later ones need.

## 6. Out of step (FR-013, FR-014)

- **Decision**: a failed sync writes its reason to `data/problems/<code>/.sync-error`; a successful one removes it. The test data answer gives `judge_error` from that file, or from `judgeCases` for lists that were already broken. `POST …/data/sync` tries again.
- **Rationale**: it has to survive a reload and be the same for every setter and API replica; the replicas already share this folder. Renaming a problem moves the folder, and the mark with it.
- **Alternatives**: a column of `judge_problemdata` is a Django table; a new table for one line per broken problem is more than needed; keeping it in the page loses it on reload.
- If even the mark cannot be written (full disk), the answer to the change still says so, and the page shows it until it is left.
- With no rows, the sync route empties the judges' files only if the mark comes from a deletion: otherwise calling it on a problem from the old site would delete its tests.

## 7. The form (FR-006, FR-007)

- **Decision**: checks and messages by the form library, not the browser: `step="any"` and no `min`. A stored value outside the limits passes while unchanged.
- **Rationale**: browser messages follow the browser's language, and its step check is what refused 0.25.

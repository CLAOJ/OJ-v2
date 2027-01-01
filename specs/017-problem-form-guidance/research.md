# Research: Problem Forms That Explain Themselves

## 1. Errors (FR-001 to FR-004)

- **Decision**: the list reads the form library's errors; a refusal is put into them with `setError`, or into the form-wide error when it has no field. Focus goes to the list, not to the first field.
- **Rationale**: one source for list and fields, so they cannot disagree. The form is several screens long: focusing a field hides that there are others.
- Refusals carry `code`, which is translated, and `field`. The English `error` stays for other clients and as a fallback.
- **Alternatives**: recognising English sentences in the web client breaks when one is reworded.

## 2. Codes (FR-005, FR-006)

- **Decision**: `CheckUnusedCode` for staff and suggestions too; the shape is also checked in `CreateProblem`, so no path can skip it. The import calls the same shape check instead of its own expression.
- The check of left-over files stays out of `CreateProblem`: the import claims the folder before it creates the problem.
- **Found**: deleting a problem leaves its judge files, so a new problem with that code would be graded with the old tests.
- **Suggestion**: in the browser, as it only fills a field. NFD removes accents, `đ` is replaced by hand.

- Copying a problem does not use `CreateProblem`; `AdminProblemClone` calls `CheckUnusedCode` itself.

## 3. Limits of a language (FR-007 to FR-009)

- **Decision**: the problem page asks `GET /problem/{code}/language-limits`, which exists, checks access and is used by nobody so far.
- **Rationale**: the problem answer is cached and shared; a second request fails on its own without touching the page.
- C++ is recognised by the key of the language starting with `CPP`.

## 4. Empty tests (FR-011, FR-012)

- **Decision**: the PATCH body uses pointers: missing leaves the file, `""` empties it.
- Judges get empty files in the archive; ZIP uploads with empty files already work.

## 5. Order (FR-013, FR-014)

- **Decision**: the page works on blocks (a loose test or a whole subtask) and sends the order of all rows once. The server reads the needed subtasks as rows before the change, writes the order, and writes their new numbers.
- Refused: a subtask before one it needs (`dependency_order`), ids that are not the problem's tests and orders that collide with tests that were not sent (`tests_changed`).
- **Alternatives**: saving each step syncs the judges once per press; dragging rows does not work on phones without a library.

## 6. PDF (FR-015, FR-016)

- **Decision**: a request field `pdf_later`. Without it an empty text and no PDF address is refused, with it `is_public` is refused.
- **Alternatives**: uploading in the create form needs a problem to upload to; phase 3 brings steps.
- After creating, the setter goes to `/data?tab=pdf`.

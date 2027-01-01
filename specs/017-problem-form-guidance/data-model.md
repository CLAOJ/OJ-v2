# Data Model: Problem Forms That Explain Themselves

No table changes.

| Value | Where | Rule |
|---|---|---|
| Code of a new problem | `judge_problem.code` | letters, digits, `_`; at most 28; unused; no files under it |
| Name | `judge_problem.name` | 1 to 100 characters |
| Order | `judge_problemtestcase.order` | no two rows of a problem share one after reordering |
| Needed subtasks | `batch_dependencies` of an `S` row | numbers of earlier subtasks, rewritten when subtasks move |

**Block** (web only): one loose test, or the rows from a start to its end line. Blocks move among each other, tests inside their block.

**Refusal**: `error` (English), `code`, `field`.

| `code` | `field` |
|---|---|
| `code_invalid`, `code_taken`, `code_files`, `code_judging`, `code_prefix` | `code` (`key` for a contest) |
| `name_long` | `name` |
| `statement_missing`, `statement_public` | `description` |
| `points`, `time_limit`, `memory_limit` | the same name |
| `limits_capped` | `time_limit` or `memory_limit` |
| `pdf_url`, `source_long`, `og_image_long` | `pdf_url`, `source`, `og_image` |
| `public_denied` | `is_public` (shown for the whole form) |

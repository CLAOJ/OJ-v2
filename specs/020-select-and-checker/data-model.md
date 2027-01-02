# Data model

No table or column changes.

## Stored, as today

| Where | What | Change |
|---|---|---|
| `judge_problemdata.checker_args`, `grader_args` | options as JSON text | none; untouched text stays byte for byte |
| `judge_problem.pdf_url` | file name, or `/pdf/<file>` of v1 | new files on disk are called `statement-<16 hex>.pdf`, as in the bucket |
| `ProblemSolutionRun.fingerprint`, `VARCHAR(64)` | what a run was judged with | new values are `2:` and the first 62 hex digits of the hash, so they fit; "" still means that the code changed |

## Checker setting, in the page

| Field | Values | Rule |
|---|---|---|
| type | the 11 of `problemdata.Checkers` | |
| language | see research R5 | fits the ending of the file; changes with it |
| kind | testlib, default, themis, cms, coci, peg | not for a `.py` checker |
| precision | 0 to 18, whole | `floats*` |
| split on | lines, whitespace | `sorted` |
| wrong spacing named | yes, no | `identical` |
| empty lines ignored | yes, no | `rstripped` |
| rest | JSON object | kept, shown under "Nâng cao" |

A value that equals the default is written only when it was written before or is chosen by the setter.

## Statement, in the page

`kind` (web, pdf) · `text` · `stored file` · `chosen file`

| Kind | Chosen file | Saving does |
|---|---|---|
| pdf | yes | sends the file, then the fields |
| pdf | no, one is stored | the fields |
| pdf | no, none stored | refuses: choose a file |
| web | any | the fields; takes a stored PDF away; needs text. The chosen file is not sent |

## State of the sample code

none → new → running → ok or failed. Every change of the tests, limits or language, and a sync error, makes ok and failed **outdated**. Undoing the change brings them back.

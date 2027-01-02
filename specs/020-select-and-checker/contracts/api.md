# API changes

No route is added. Permissions stay, except as said for `pdf_url`.

## `GET /api/admin/problem/{code}`

| Field | Type | Meaning |
|---|---|---|
| `failed_checks` | string[] | names of check codes that did not do what is expected; empty unless `sample` is `ok` |

## `GET /api/admin/problem/{code}/data`

| Field | Type | Meaning |
|---|---|---|
| `grading_options` | `{languages: [{key, name, extensions, interactor_only?}], kinds: string[], interactor_kinds: string[]}` | what a checker or interactor can be in; `interactor_only` is set for Python |

Languages that need Python are left out for an administrator of an organization.

## `POST /api/admin/problem/{code}/data`, `type=config`

400 `bad_option` with `option` when a **changed** `lang`, `type`, `precision`, `split_on`, `pe_allowed` or `filter_new_line` is not allowed.

## `POST /api/admin/problem/{code}/solutions/run`

Hands over tests that did not reach the judges first. 409 `tests_not_synced` when that fails.

## `PATCH /api/admin/problem/{code}`

`pdf_url: ""` is taken from everyone who may edit the statement. Other values stay for site staff and are ignored from others, as today. 400 `statement_missing` when a PDF is taken away and no text is left.

## `POST /api/admin/problem/{code}/pdf`

413 `pdf_too_large` above 20 MB, 400 `not_pdf` by content, also without a bucket.

## `GET /api/problem/{code}/pdf`

From disk: up to 20 MB, was 10.

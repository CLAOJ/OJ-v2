# Research: Suggestions and Admin Overview

## R1. One table or three

- **Decision**: one table `suggestion` with a `kind` and the content as JSON; files, events and drafts in tables of their own.
- **Rationale**: state, limits, notices, comments and the queue are the same for all three. The content is only ever read whole, by the form that wrote it.
- **Alternatives considered**: a table for each kind (three times the same code); hidden problems as today (needs code, points and limits, and every place that reads problems would have to know about them).

## R2. Where files live

- **Decision**: `data/suggestions/<id>`, uploaded in slices with the existing `saveChunk`/`joinChunks`, served only through the API as downloads or, for a PDF and an image, inline with `nosniff`.
- **Rationale**: accepting reads the files as local files anyway, and the disk is the one that holds problem data. Slices pass the proxy limits. An uploaded file belongs to its uploader and to no suggestion until one names it; such files go after a day.
- **Alternatives considered**: the private bucket (a second way for sites without one, and a download before every accept).

## R3. Making drafts

- **Decision**: split `importPolygon` into "read the package" and "create a hidden problem out of these parts, and return how to undo it". Material of a suggestion is turned into the same parts. An exam makes its problems one after the other and undoes all of them if one fails.
- **Rationale**: the import already handles files, judge data, the bucket and clean-up of its own problem only. Without a second version there is one place to be right.
- **Alternatives considered**: calling the import over HTTP; one database transaction (files are not in it).

## R4. Deciding once

- **Decision**: a decision first moves the row from `waiting` to `accepting` with a condition on state and version, works, then writes the result. A failure puts it back. An `accepting` row older than 15 minutes counts as waiting again.
- **Rationale**: making an exam can take a minute, too long for a row lock; two reviewers must not both succeed. `accepting` is shown as waiting.

## R5. Who may edit a draft

- **Decision**: `suggestion_draft` names each problem or exam that an accepted suggestion made and its suggester. The row is deleted when the object is published, so that hiding it again later gives nothing back. `CanEditProblem` and the exam routes ask one function.
- **Rationale**: the suggester column of a problem stays forever and today's rule needs a permission.
- **Limits for such a person**: name, statement, limits, points, types and tests. Not publishing, deleting, renaming, changing people or organizations, nor **custom checkers, graders and their files**: a Python checker runs on the judge outside the sandbox. Holders of today's permission keep what they have. While a contest uses the problem, the suggester neither sees nor edits it, nor submits to it. Uploads are limited to a zip of 256 MB and 512 MB of tests for one problem, and the limits of the problem to 10 seconds and 1 GB.
- **Reviewers** (`judge.manage_suggestions`) edit every draft, and hidden problems with a suggester that no contest uses. The latter are suggestions made the old way, which have no draft row; a problem that was suggested, published and hidden again cannot be told apart from them, and is included.

## R6. Reading test archives

- **Decision**: `utils.ExtractZIP` decides whether an archive is understood; if not, its message becomes a note and the file is kept. For one archive with several problems, the folder that leads to the tests is the group: Themis (`BAI1/Test01/BAI1.INP`), `bai1/01.in`, one wrapping folder allowed. Groups are matched to problems by name, then by order. A preview reads only names, never contents.
- **Rationale**: Themis folders are what Vietnamese teachers have. Existing pairing already accepts such names within one problem.
- **Alternatives considered**: `PairTestCases` over the whole archive (would mix problems).

## R7. Pages of a paper

- **Decision**: `pdfcpu` cuts the chosen pages. A PDF it cannot read is used whole, with a note. An encrypted PDF is accepted on upload and falls under the same rule; the reviewer is told when a statement cannot be read. The upload only looks for the end mark, since unpacking a hostile PDF takes far more memory than the file. Pages outside the paper are refused when accepting.
- **Rationale**: already in the module graph; pure Go.

## R8. Notices

- **Decision**: a table `admin_notice` is the outbox. A loop runs every 15 seconds. For each kind: if nothing was sent in the last 10 minutes, everything pending goes out as one message; else it waits. Rows are claimed by an update, mail and Discord are marked separately, and a failure is tried 5 times and then kept with its error, which the dashboard shows to superusers.
- **Rationale**: "first at once, the rest as a summary" falls out of one rule, survives a restart and works with several replicas.
- **Tickets**: Discord stays as it is; only the mail is new and goes through the outbox. Clarifications do not use it.
- **Alternatives considered**: asynq unique tasks (combining needs state anyway); goroutines as for tickets (lost on restart, failures unseen).

## R9. Trends

- **Decision**: count submissions, and distinct submitters, in two equal windows ending now, without unlisted accounts, like the other statistics. Cached in Redis for a minute.
- **Rationale**: the last login is overwritten, so it cannot tell who was active last week. `judge_submission.date` has an index.

## R10. Limits

- **Decision**: count rows under a lock on the suggester's profile row, as clarifications do. Spam marks are a time stamp on the suggestion, and the block is worked out from the last two: taking a mark back lifts it. Nothing else is stored.

## R11. Logo

- **Decision**: an organization's logo is a URL. An emoji or icon becomes a small SVG drawn by the site from a fixed list in `claoj-web/public/org-icons/` (Lucide, ISC licence, already used by the site); emoji come from a fixed list as well. An uploaded image goes through the existing image upload.
- **Rationale**: the logo column takes a URL and all pages show it already. User-made SVG is never accepted.

## R12. Entry points

- **Decision**: one component. Eligibility comes from `GET /suggestions/eligibility`, asked only on the three list pages. When it is not met the button is `aria-disabled` but focusable, and a press opens the explanation, so that touch and keyboard work.

# Quickstart: checking Suggestions and Admin Overview

Prerequisites: `scripts/dev.sh up`, `scripts/dev.sh web`. Accounts are in `docs/local-testing.md`; the password is `claoj123`. Mail and Discord are off locally: pending notices are in `admin_notice` (`scripts/dev.sh sql`).

1. **Automated**: `scripts/dev.sh test`.
2. **Eligibility**: `/problems`, `/exams` and `/organizations` as a guest, `newbie`, a user at 1400 or above, and `admin`. Dimmed buttons explain themselves on hover, focus and tap. No button on a problem, contest, exam attempt or submission.
3. **Problem**: as a cyan user suggest a name and a PDF; then one with an odd archive; then a Polygon package. Sending the same file again is refused.
4. **Review**: as `admin` open the queue from the dashboard, accept the first. The draft is hidden, has the PDF and names the suggester. As the suggester, edit its statement; publishing and the checker are refused. Publish as `admin`; the suggester can no longer edit it.
5. **Exam**: a paper of several pages, three problems, one archive in Themis layout, a new category. Accept with page ranges.
6. **Organization**: as `newbie` with a proof photo, and as a blue user without. Accept; the requester administers it. Another user gets 404 for the photo.
7. **Limits**: a sixth waiting suggestion of a new suggester is refused and the text stays.
8. **Overview**: counts match the pages behind them, for `admin` and `moderator`. As `setter` open an organization's overview.

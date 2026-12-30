# Data Model: Contribution Points

No table or column is added. All user columns below hold `judge_profile.id`.

## Point values

One row in `judge_miscconfig`: `key = 'contribution_values'`, `value` = a JSON object.

| Key | Default | Source |
|---|---|---|
| `problem_author` / `problem_curator` / `problem_tester` | 20 / 10 / 5 | problems |
| `contest_author` / `contest_curator` / `contest_tester` | 30 / 15 / 10 | contests |
| `editorial_author` | 10 | editorials |
| `suggestion` | 20 | suggestions |
| `exam_suggestion` | 5 | exams |
| `ticket` | 10 | tickets |
| `comment_vote` | 1 | comments |
| `blog_vote` | 1 | blog posts |

**Validation**: whole numbers from 0 to 1000. Saving needs all twelve. Reading replaces a missing
or invalid entry with its default and ignores unknown keys.

## Sources

| Source | Rows | Counts when |
|---|---|---|
| `problems` | `judge_problem_{authors,curators,testers}` | `is_public` and not `is_organization_private` |
| `suggestions` | `judge_problem.suggester_id` | same as problems |
| `exams` | accepted `suggestion` rows of kind `exam` | the exam `is_public` |
| `contests` | `judge_contest_{authors,curators,testers}` | `is_visible`, `end_time <= now`, not `is_private`, not `is_organization_private` |
| `editorials` | `judge_solution_authors` | `is_public`, `publish_on` empty or `<= now`, and its problem counts |
| `blogs` | `judge_blogpost_authors` | `visible`, `publish_on <= now`, `organization_id` empty |
| `comments` | `judge_comment.author_id` | not `hidden` |
| `tickets` | `judge_ticket.user_id` | `is_contributive` |

`valid_until` of an editorial and `access_code` of a contest are not looked at.

## Breakdown (computed, not stored)

For each source: `count` (items) and `points`.

- **Problems and suggestions share one award per problem**: the highest value among author,
  curator, tester and suggestion. On a tie the first in that order wins. The item is counted
  under `suggestions` only if the suggestion won, otherwise under `problems`.
- **Contests**: one award per contest, by the same rule.
- **Editorials, exams, tickets**: `count × value`.
- **Comments, blogs**: `sum of scores × value`; `count` is the number of comments or posts.
- An item whose value is 0 is still counted, with 0 points.

## Total

`judge_profile.contribution_points` = sum of the eight `points`. May be negative.
Only `contribution.Recalculate` writes it.

| Event | When the stored total follows |
|---|---|
| Vote on a comment or post, ticket mark changed | before the request answers |
| Values saved | before the request answers, or by the loop if that fails |
| Problem created or edited (suggestion accepted, hidden, roles) | before the request answers |
| Suggested exam saved or deleted | before the request answers |
| Anything else | next loop run, at most 12 hours plus its duration. Profiles do not wait: they compute the total live |

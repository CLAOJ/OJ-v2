# Review of the screens: organization roles

Walked through on 2026-12-30 in a browser against the local stack with mock data, at 1280 and 375 px,
one screen also in dark mode. Each story was done by its own account, from creating the organization to dissolving and restoring it.

| Story | What was done | Steps |
|---|---|---|
| Teacher new to the site | Empty list explains what an organization is, form says that a proof is needed, staff accept, badge "1" on the avatar leads to the accepted request, the management page lists the next steps | 1 form |
| Administrator | Invites a pasted list and sees who does not exist, appoints a deputy, tries to leave as the last administrator, dissolves by typing the name | 2 presses to appoint; 3 and the name to dissolve |
| Deputy | Sees the badge, ignores a request (badge 0, sender still sees "waiting"), accepts it later from the ignored ones, writes a post, sees no settings and may only remove ordinary members | 2 presses to decide |
| Member | Opens the organization's contests, reads posts, is told why they may not post | 2 presses to a contest |
| Outsider who wants to join | Asks, sees that it waits, can withdraw; is invited and accepts or declines on the page or in the notification | 2 presses |
| Outsider who wants to do harm | Every management address refuses; the API is covered by `organization_roles_test.go` for administrator, deputy, member and outsider | - |

## Found and fixed

- "My suggestions" counted notices for reviewers, so staff saw "31". It counts answers to one's own suggestions only.
- An accepted suggestion was counted but not marked in the list, as its notification leads to what came of it.
- Decline was unreadable in the bell's panel; the title and text of the leave dialog stood side by side on a phone.
- The chosen tab of the management page could be out of sight on a phone.
- Asking to join stood beside an open invitation. Only the answer is offered now.
- Answering an invitation in a notification sent a needless request that failed.
- Staff saw a dissolved organization in the ordinary list too.
- Cancelling a post led to the site's blog; it leads back now.

## Not covered

- Exams with enough takers do not exist in the mock data; the number and the order are covered by tests on MariaDB and SQLite.
- Erasing after 30 days is covered by tests only.

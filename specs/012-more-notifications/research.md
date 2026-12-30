# Research

1. **One row per person, not one shared row with a read mark per person.** Lists, counts, reading and deleting stay as they are, and people who join later never see old ones (FR-008). 50,000 short rows a few times a week are little, and they are deleted after 30 days. *Alternative*: a shared row; every query on notifications would have to join it.
2. **A sweep instead of a call wherever something is saved.** Contests become visible from the admin area, from an organization, from v1 and by restoring an organization; posts when their time comes. One comparison finds all. *Alternative*: hooks; each forgotten one loses notifications, and saving would wait.
3. **Once only**: table `notification_event` has one row for each thing told, with the last person reached. A batch and the new position are saved in one transaction, which only succeeds if the position is still the one that was read. So a second replica or a restart continues, and nobody is told twice.
4. **First start**: the sweep runs once without sending and marks all it finds as told (FR-007).
5. **Moved or cancelled**: `contest_notice` keeps the time that registered people were told last. It is compared for contests that somebody registered for.
6. **Changed scores**: the three places that recalculate a participation note the score before the first change, if the contest is over and the submission was judged again. The sweep tells the difference once nothing of that participation is being judged. A first result that arrives after the end is not a change. *Alternative*: comparing all scores of past contests every minute.
7. **Ratings**: the shown rating before and after, taken in the transaction of `RateFrom`. People rated in the contest for the first time are always told; others only if their rating or place differs. Loss of rating by not taking part is not told.
8. **Access**: `notification_subject` stores what a notification is about. Lists and counts add a condition for each kind of subject the reader has, with the rules of the pages themselves. Hidden ones come back if the contest does.
9. **Merging** replies: the number is counted again from the comments since the first unread one, so a deleted reply is no longer counted.
10. **"What's new"** is a table of its own: posts have one language and would also appear on the home page.

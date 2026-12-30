# Quickstart: Checking Timed Mock Exams

Setup: `scripts/dev.sh reset` (erases local test data) and `scripts/dev.sh web`. Accounts are in `docs/local-testing.md`.

1. **Tests**: `scripts/dev.sh test`.
2. **Practice**: as a student open an exam, start it in practice mode, submit one right and one wrong solution. Results show at once; the clock runs on a second device too. Finish: the result page shows both scores.
3. **Exam mode**: the same. Until the end both submissions look alike to the student, to a guest and to staff: submission page, list with the "accepted" filter, profile, problem list, exam page. A compile error shows.
4. **End by itself**: shorten `ends_at` in the database and wait. Results appear within a minute without any page open.
5. **Contest**: joining one during an attempt is refused, and starting an attempt during a contest too.
6. **Cutoffs**: as a publisher enter maximum scores and cutoffs; finish attempts below and exactly at one.
7. **Real judge**: repeat 3 with the local judge.

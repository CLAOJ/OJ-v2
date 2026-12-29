# Quickstart: Exam Library

Needs the local stack ([docs/local-testing.md](../../docs/local-testing.md)): `scripts/dev.sh reset`, then `scripts/dev.sh web`. Accounts use the password `claoj123`. The seed has published exams, one draft, and problems that fit no exam yet.

1. **Browse as a guest**: `/exams` shows categories with counts; choose one, open an exam, open a problem. Go back: the filters are kept. The draft is nowhere, and its address gives 404.
2. **Search**: a name typed without accents and in another order finds the exam. Every filter value offered leads to at least one exam.
3. **Merged provinces**: filter by Tây Ninh finds the Long An exam; filter by Long An finds only that one.
4. **Progress**: as `student`, counts and marks match the problem list. "Show points" and "Show topics" are off at first; topics are not in the page source.
5. **Problem page**: a problem of an exam links to it and to its siblings. Inside a contest with that problem the box is gone; after leaving, it is back.
6. **Incomplete exam**: an exam with a higher original number shows "x of y problems available" in the list and on its page.
7. **Suggestions**: as `setter` (edits, cannot publish), open Admin → Exams → Suggestions, review one, save. It is a draft. Dismiss another and bring it back.
8. **Publishing**: `setter` cannot change a published exam. `admin` publishes the draft, changes its address, and the old address redirects.
9. **Conflicts**: open one exam in two tabs and save both: the second is refused and keeps its text.
10. **Phone**: repeat 1, 5 and 7 at 390 px, in light and dark.

Automated: `scripts/dev.sh test`.

Speed (SC-008): fill 1,000 exams of 5 problems on the local MariaDB and time `/api/exams`, a search and `/api/exam/{slug}`.

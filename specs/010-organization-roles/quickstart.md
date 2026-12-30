# Quickstart

1. `scripts/dev.sh up`, web on port 3200, accounts in `docs/local-testing.md`.
2. `scripts/dev.sh test`, and `npm run ui:check`.
3. Walk through the stories, at 1280 and at 375 px, writing down steps and problems in [review.md](review.md):
   - `newbie`: "My organizations" is empty and explains itself; request an organization with a proof; it waits.
   - `admin`: accept it. `newbie`: invite `an_nguyen`, make them a deputy.
   - `an_nguyen` as a deputy: accept, ignore, remove, create a contest, change posting; try to appoint by a direct request.
   - `binh_tran` as an outsider: ask, be ignored, still see "waiting", withdraw and ask again; the badge stays away.
   - A member: join the running contest, open a problem, read and write a post from the home page.
   - `setter` as the last administrator: leave, read why, hand over; dissolve another organization; `admin` restores it.
4. Rating rule on and off in the admin area: the text on `/ratings` follows.
5. `/exams` sorted by people who sat them.

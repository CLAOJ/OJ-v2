# Trying it out

Start the local stack with `scripts/dev.sh up`, `web` and `judge`; accounts are in `docs/local-testing.md`.

1. **The reported fault**: import `spiderman-12$linux.zip` under "Tạo bài tập", "Nhập từ Polygon". The preview says 50 tests of 2 points, without a table of subtasks. After creating, Test shows 50 tests and no subtask. Run the sample code: accepted, 100 of 100.
2. **Partly right**: a solution right on some tests gets the sum of their points.
3. **Groups**: complete groups with dependencies, each-test groups with and without them, both beside single tests. Compare with the table in [data-model.md](data-model.md).
4. **Judging**: an interactor that always passes with a checker that refuses; a checker with `common.h`; a problem with `sum.inp` and `sum.out`. Then change the limits and save the checker settings, and submit again.
5. **No points**: once with each choice of scoring; then groups without points.
6. **Limits**: a package with 120 s. The preview asks for another value, and creating works after it.
7. **Pictures**: one `.png` with and one without ending, one `.eps`, one missing. Look at 375 px.
8. **Suggestion**: suggest a problem with a package that gives notes, and accept it.
9. **The column**: on a database where `points` is still `BIGINT`, start two API servers at once. Both run, the type is `double`, count and sum of points are as before. Start again: nothing happens.
10. **Nothing half-made**: use a code twice, and break off while creating. No problem, file or picture stays.

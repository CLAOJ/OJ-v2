# Quickstart: Checking the Feature

```bash
scripts/dev.sh up && scripts/dev.sh web   # second terminal: scripts/dev.sh judge
```

Sign in as `admin` (password in `docs/local-testing.md`).

1. **Exact saving**: set a problem to 0 points, 0.25 s and 64000 KB through the API, rename it in the form, and read it again: only the name differs. In two windows change points and name; both stay.
2. **Limits**: 0.25, 0.125 and the four quick choices save. 0, -1, 60.5, 0.0005 s, 0.5 MB and -5 points each show a message at the field. The same values through the API: 400.
3. **Real judge**: with 0.25 s, a program running 0.1 s is accepted and one running 0.6 s is not.
4. **Last test**: delete the only test and submit: refused, no submission stored. Add a test: graded with it.
5. **Subtasks**: three subtasks, the third needing both others; delete the first by its start line. The third now needs subtask 1. Delete the only test of a subtask: the question names the subtask.
6. **Out of step**: make the judge folder of the problem read-only, change a test, and reload: the notice stays. Make it writable and press "Đồng bộ lại": it goes.
7. Repeat 2 and 6 at 375 px, in English, and in the dark theme.

Automated: `scripts/dev.sh test`.

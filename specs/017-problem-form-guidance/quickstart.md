# Quickstart: Checking the Feature

```bash
scripts/dev.sh up && scripts/dev.sh web   # second terminal: scripts/dev.sh judge
```

Sign in as `admin` (password in `docs/local-testing.md`).

1. **Errors**: save a new problem without a name, with the code `a b` and 90 seconds: three entries, each leads to its field. Use the code `aplusb`: the refusal stands at the code.
2. **Codes**: type the name "Đường đi": `duong_di`. Send `a/b`, 29 characters and a deleted problem's code through the API: refused.
3. **Language limits**: give a problem own limits for Python 3 and C++17; switch languages as `student`.
4. **Tests**: drop `1.in` and `1.out`; add a test without input; empty an output and open it again; submit to the real judge after each.
5. **Order**: three subtasks, the third needs the first. Move the second to the top and save: the third needs the second now, which is the same subtask. Move the third to the top: refused.
6. **PDF**: create with "Đề bài là file PDF" and no text; the upload opens.
7. Repeat 1, 3 and 5 at 375 px, in English and in the dark theme.

Automated: `scripts/dev.sh test`.

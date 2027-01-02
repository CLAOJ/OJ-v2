# Trying it out

`scripts/dev.sh` with MariaDB, and `scripts/dev.sh judge` for the real judge. As administrator, and as a setter with `edit_own_problem`.

1. **Checker**: new problem, own program, a testlib checker from a file. At most four choices, no typing. A right and a wrong solution get AC and WA.
2. **Each option once**: every type, kind and language with the smallest program for it, and a `.py` checker and a `.py` interactor. Compare `init.yml` with what was chosen.
3. **Old settings**: copy `init.yml` of every problem that has a checker; open, change one thing, save, change it back, save. No difference but the order of keys.
4. **Advanced box**: type `{"lang":`; saving is off and the fields stay. Type an unknown option; it is announced and kept.
5. **Select boxes**: every page that has one, light and dark, 375 and 1440 px, keyboard only once per shape; in Chromium, WebKit and Firefox. One on an iPhone, by the user.
6. **Judging again**: with a passed sample code add, replace, reorder and delete a test, change points, save the checker and the interactor. Each time the warning comes without a reload and "Chấm lại" ends it. Undo a change: "Đạt" is back.
7. **Wrong test**: the warning says the sample code fails. Right test with a check code that now passes: the second warning names it.
8. **Judges out of reach**: make the data folder unwritable, change a test. "Đạt" is gone, and "Chấm lại" says that the tests cannot be handed over.
9. **PDF, new**: choose a file, one press, the next part opens, the statement shows. Again with the network cut after the problem was made: "Gửi lại" works.
10. **PDF, replaced**: public problem, ask for the statement in a loop while replacing. No failed answer.
11. **PDF to text and back**: what was typed stays; saving as "Soạn trên web" takes the PDF away; without text it is refused.
12. **Odd files**: a picture called `.pdf`, 21 MB, a PDF with a password.
13. **Others**: the same as the administrator of an organization, as the suggester of a draft, and as someone who may only create.

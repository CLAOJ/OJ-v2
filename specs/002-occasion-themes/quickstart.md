# Quickstart: checking occasion themes

Needs the local stack from [docs/local-testing.md](../../docs/local-testing.md).

```bash
scripts/dev.sh up
scripts/dev.sh restart   # after a Go change; without it the page says "Could not load the theme schedule."
scripts/dev.sh web       # http://localhost:3200, password claoj123
scripts/dev.sh test      # all automated checks
```

A change shows on the site after up to a minute.

## 1. Looks (story 1)

1. On `/admin/site-theme`, choose "Always use", pick each theme in turn, save, and open `/` in light and dark mode, and at 390 px.
2. Open `/problem/aplusb`: the colours stay, nothing falls.
3. Click the theme button in the navbar and reload after each click: nothing falls; then the normal look,
   with no flash of the theme; then the full theme. Do the same as a guest and on a phone.
4. 30/4: red navbar, blue links and buttons, the flag on the logo with red on top, only doves falling.

## 2. By hand (story 2)

1. As `admin`, choose "Always use", pick Halloween and save: the page says "set by hand", warns that the
   schedule does not run, and visitors see Halloween.
2. Pick "Default" and save: the site has its normal look.
3. As `student`, open `/admin/site-theme`: refused.
4. Open the audit log: the changes are there.

## 3. By date (story 3)

1. Choose "Follow the schedule", add a row whose days include today and save: the row says "Running"
   and the page says until when.
2. Move its days away from today and save: "Upcoming" or "Past", and the site has its normal look.
3. Press "Schedule" on the previews of 20/11 and 24/11, move the first day of 24/11 to 20/11 and save:
   refused, naming both rows, and the picked days stay on the page.
4. Press "Schedule" on the previews of Tết and Valentine's Day and save: accepted, and the page says
   that Tết shows on days they share.
5. Move the last day of the yearly Tết row to before the first day of Tết and save: refused.

The rules, stored settings and routes are in the [theme schedule](../../docs/superpowers/specs/2026-12-28-site-theme-schedule-design.md).

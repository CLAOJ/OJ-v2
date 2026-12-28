# Quickstart: checking occasion themes

Needs the local stack from [docs/local-testing.md](../../docs/local-testing.md).

```bash
scripts/dev.sh up
scripts/dev.sh restart   # after a Go change; without it the page says "Could not load the site themes"
scripts/dev.sh web       # http://localhost:3200, password claoj123
scripts/dev.sh test      # all automated checks
```

A change shows on the site after up to a minute.

## 1. Looks (story 1)

1. Turn on each theme on `/admin/site-themes` and open `/` in light and dark mode, and at 390 px.
2. Open `/problem/aplusb`: the colours stay, nothing falls.
3. Click the theme button in the navbar and reload after each click: nothing falls; then the normal look,
   with no flash of the theme; then the full theme. Do the same as a guest and on a phone.
4. 30/4: red navbar, blue links and buttons, the flag on the logo with red on top, only doves falling.

## 2. By hand (story 2)

1. As `admin`, turn on "Show now" for Halloween, then for Noel: only Noel is on.
2. Turn Noel off: the page says that no theme is showing.
3. As `student`, open `/admin/site-themes`: refused.
4. Open the audit log: the changes are there.

## 3. By date (story 3)

1. Give a theme days that include today and turn on "Show by itself": it shows, and the page says
   that it is because of the date.
2. Move its days away from today: the site has its normal look.
3. Turn on 20/11 and 24/11 and move the first day of 24/11 to 20/11: refused, with both names and the
   day, and the picked days stay on the page.
4. Change "Days before Tết": the dates below it follow.

See [data-model.md](data-model.md) for the rules and [contracts/api.md](contracts/api.md) for the routes.

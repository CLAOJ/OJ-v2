# Quickstart: checking the new themes

Needs the local stack from [docs/local-testing.md](../../docs/local-testing.md).

```bash
scripts/dev.sh up
scripts/dev.sh restart   # after a Go change; also creates user_preference
scripts/dev.sh web       # http://localhost:3200, password claoj123
scripts/dev.sh test      # all automated checks
```

A theme change shows after up to a minute.

## 1. Looks (story 1)

1. In Vietnamese, on `/admin/site-theme`, choose "Always use", pick each new theme, save, and open `/` in
   light and dark mode, at 320, 390 and 1440 px. Compare with FR-001. No sideways scrolling.
2. Open `/problem/aplusb`: the colours stay, nothing falls.
3. With 27/7: nothing falls on `/` either. The theme button only goes between the theme and the normal
   look. Then pick Trung Thu: the button has its three steps again.
4. Compare the previews of Noel, 20/11, Giỗ Tổ and 27/7, first with their names covered.

## 2. Lunar days and the schedule (stories 2 and 3)

1. Empty the schedule, press "Schedule" on all fourteen previews and save: accepted.
2. Check Giỗ Tổ 14/04 – 16/04/2027 and Trung Thu 10/09 – 15/09/2027, both "Upcoming".
3. Move the last day of the yearly Giỗ Tổ row before 16/04/2027 and save: refused, naming the row and Giỗ Tổ.
4. Move the first day of Trung Thu to 09/09/2027 and save: refused because of 2/9 (they meet in 2033).

The dates of all years, and 28/4/2034, are covered by `go test ./api/v2/ -run 'Theme|Lunar'`.

## 3. English users (story 4)

Schedule 27/7 with days that include today, and leave its English switch off.

| Who | Language | Sees |
|---|---|---|
| guest | Vietnamese | 27/7 |
| guest | English | normal look |
| `student`, option off | English | normal look |
| `student`, option on | English | 27/7, at once after saving and on each reload without a flash |
| `student`, option on, after logging out | English | normal look |
| `student`, option off | Vietnamese | 27/7 |

Then turn on the English switch of 27/7: the English guest sees it too. Turn it off, choose 27/7 with
"Always use": the English guest has the normal look and the admin page says so.

## 4. Page cache

```bash
docker run --rm --add-host v2_backend:127.0.0.1 --add-host v2_web:127.0.0.1 \
  -v "$PWD/scripts/v2-nginx/v2.conf:/etc/nginx/conf.d/default.conf:ro" nginx:stable nginx -t
```

Through nginx (`docs/deployment.md` §9), as a signed-in English user, open `/problems` with the option
on, and within 15 seconds in another browser as a user with it off. Each gets their own look. A guest
who sends `vn_occasions=1` gets the normal look.

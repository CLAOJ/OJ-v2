# Quickstart: Lunar Calendar Switch for Theme Schedules

Start the local stack (`docs/local-testing.md`) and open `/admin/site-theme` as an admin.

1. **Lunar row**: press "Schedule" on Giỗ Tổ. The switch is on, the row reads 08/03 – 10/03 with no year, and
   the solar days 14/04 – 16/04 are below it. Save and reload: the same.
2. **Switch**: turn it off. The row reads 14/04 – 16/04, and a note says that the festival moves. Turn it on:
   08/03 – 10/03 again.
3. **Every year**: turn it off. The year appears. Turn it on: the year goes.
4. **Clash**: add two rows for the same week. A warning names both and the days, and saving works. Move the
   lower one up: the warning names the other theme.
5. **Old schedule**: put a value from before the release into `site_theme`, and open the page. Yearly Tết,
   Giỗ Tổ and Trung Thu rows have the switch on and the same next run.
6. **Phone**: repeat 1–4 at 390 and 320 px, in Vietnamese and English, light and dark.

Automatic checks: `scripts/dev.sh test`.

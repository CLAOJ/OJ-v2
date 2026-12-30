# Quickstart: Permission Groups and Name Styles

`scripts/dev.sh up`, `scripts/dev.sh web`, http://localhost:3200, password `claoj123`.

1. As `admin` open the members page, the editor of `student`, then "Nhóm & Quyền hạn" without a reload: both groups are there, with permissions. Then the other way round.
2. Create a group: Problems "Own", Comments "Manage". The summary names both, and that the group needs the admin area. Copy it.
3. In the editor of `student`, tick the group: the switch goes on with a note. Save; sign in as `student`: the admin area opens.
4. Untick it: the switch goes off. Set it against the groups, save, and find the person with the filter on the members page.
5. Tie a style to the group. `student` shows it. Try to give it to `newbie`: it is not offered, and the API refuses.
6. Ban `student` for a day, then lift it: "banned", then the style again.
7. Set "No style" for `admin`: the name is plain. Take the role from the only superuser: refused.
8. With only `judge.change_license` and access, sign in and change a licence.
9. Repeat 2 to 5 at 375 px and in dark mode.

# Quickstart: Occasion Greetings on Accepted Submissions

`scripts/dev.sh up`, `scripts/dev.sh web`, `scripts/dev.sh judge`. Accounts are in [local-testing.md](../../docs/local-testing.md).

1. As `admin`, pick Tết by hand on the site theme page and save. As `student`, open an accepted submission: picture, "Chúc mừng năm mới! (AC)", green. A wrong one and the list look as always. In English nothing changes until the occasions are switched on in the settings.
2. Step through the theme button on that page: greeting, greeting, usual badge, greeting, each at once. Reload with the normal look: the greeting never appears.
3. Submit a correct solution and keep the page open: the greeting comes with the result.
4. Change the text of Tết, empty the English one, save: both hold after a minute. "Dùng câu mặc định" and save brings them back. 41 characters are refused, with the theme and language named, and stay in the field.
5. With a longest greeting (40 characters) at 375 px, light and dark: two lines, nothing cut off.
6. `scripts/dev.sh test`.

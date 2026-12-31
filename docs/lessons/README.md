# Writing and launching guided lessons ("Khóa học")

## Courses
- `/learn` lists the public courses; `/learn/khoa/<slug>` is one course. Each has its own stages, lessons,
  tracks, numbering, enrolments and statistics.
- Admin → Courses: choose the course at the top. Someone with `judge.publish_lesson` can add one ("New course"),
  edit it and hide it. A new course is hidden: write its lessons, then tick "Public".
- A hidden course hides its lessons and tracks everywhere, whatever their own state.
- Lesson addresses are `/learn/<slug>` for every course, so a slug is used once across all of them. Start those of
  a language course with its name: `cpp-mang`, `python-list`. Track slugs are shared the same way.
- A lesson, stage or track cannot move to another course, and a lesson can only build on lessons of its own.
- Only a hidden course without stages and tracks can be deleted.

## Lesson template
Lessons are in Vietnamese. In this order:
1. What it is and when to use it
2. Worked example
3. Sample code (C++ and Python in Stages 1-2; C++ is enough later)
4. Common mistakes
5. "Đọc thêm" (further reading)
6. Practice: not in the text; attach problems below the editor, easy to hard,
   each marked required or "Không bắt buộc" (optional)

**Do not copy VNOI text, images or code without VNOI's permission.** Use its
topics as a reference, write your own, and link to it under "Đọc thêm".

## Writing in the editor
- A ```` ```cpp ```` block directly followed by a ```` ```python ```` block becomes C++/Python tabs.
- No tabs are made inside spoiler or `<details>` blocks.
- Reference-style links and footnotes do not work across a tab pair: use inline links.
- Stage descriptions accept Markdown.
- To publish, a lesson needs a title, slug, text and at least one required problem. Every
  attached problem must be public and not organization-private.
- Changing the slug of a published lesson breaks links to its old address. Only drafts can be deleted.
- **Unsaved text:** browser Back, switching language and logging out do not warn you. Save first.

## Permissions
| Permission | Allows |
|---|---|
| `judge.edit_lesson` | create drafts, edit any draft, preview |
| `judge.publish_lesson` | also change, publish and unpublish live lessons; manage courses and stages; reorder; delete |

Superusers have both. To grant them to others, a superuser opens **Admin → Groups** and creates a
group (e.g. "Lesson authors") with the permission ticked, then opens **Edit group** on its card to
add members. Authors need not be staff; they open the editor from the user menu ("Write lessons").

## Launch
Do this after the first stage is written and checked.
1. Merge to `main`.
2. In Admin → Courses, create the six stages:
   First programs · Basic thinking · Core techniques · Search and graphs ·
   Dynamic programming · Advanced (give them Vietnamese names).
3. Grant the permissions.
4. Create the Stage 1 lessons, paste in the text and attach the problems.
5. Before the first publish, apply the nginx change under "Unpublish and guests" below.
6. Publish Stage 1.
7. Admin → Navigation: add a row with key `learn`, label `Lộ trình`, path `/learn`,
   regex `^/learn`. The menu shows it within about a minute.

The home card appears by itself once a lesson is published.

### Unpublish and guests
**Until this change is applied, "Unpublish" does not reliably hide a lesson from guests.** The
page cache (`scripts/v2-nginx/v2.conf`) stores only 200 answers and serves the old copy while
updating. Once a lesson answers 404, guests can keep getting the old page for as long as people
keep visiting it; it clears only after about 10 minutes without a visit.

The fix is `proxy_cache_valid 200 404 15s;` in place of `proxy_cache_valid 200 15s;` under
`location /`. It affects every guest page and the file is copied to the host by hand (see the
nginx section of `docs/deployment.md`), so it needs the site owner's decision and is not part
of a merge.

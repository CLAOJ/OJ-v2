# Writing and launching guided lessons ("Lộ trình")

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
- The slug cannot change after the first publish. Only drafts can be deleted.
- **Unsaved text:** browser Back, switching language and logging out do not warn you. Save first.

## Permissions
| Permission | Allows |
|---|---|
| `judge.edit_lesson` | create drafts, edit any draft, preview |
| `judge.publish_lesson` | also change, publish and unpublish live lessons; manage stages; reorder; delete |

Superusers have both. To grant them to others, a superuser opens **Admin → Groups** and creates a
group (e.g. "Lesson authors") with the permission ticked, then opens **Edit group** on its card to
add members. Authors need not be staff; they open the editor from the user menu ("Write lessons").

## Launch
Do this after the first stage is written and checked.
1. Merge to `main`.
2. In Admin → Learning path, create the six stages:
   First programs · Basic thinking · Core techniques · Search and graphs ·
   Dynamic programming · Advanced (give them Vietnamese names).
3. Grant the permissions.
4. Publish Stage 1.
5. Admin → Navigation: add a row with key `learn`, label `Lộ trình`, path `/learn`,
   regex `^/learn`. The menu shows it within about a minute.

The home card appears by itself once a lesson is published. Signed-out pages are cached
briefly, so a guest can see an unpublished lesson for a short while.

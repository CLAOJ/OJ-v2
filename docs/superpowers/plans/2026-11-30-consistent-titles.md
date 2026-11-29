# Plan: consistent page titles (claoj-web)

**Goal:** every public page has its own Vietnamese title in the form `<page> | CLAOJ`. The site name is the same everywhere, `og:title` matches `<title>`, and no title says "DMOJ" or uses English fallbacks.

**Found live on 2026-11-30:** 26 crawled pages show the default "Hệ thống chấm bài tự động CLAOJ". The home page says "CLAOJ - Nền tảng Lập trình Thi đấu". Contests read "HSGQG 4.11.2026 - DMOJ | CLAOJ". Fallback titles are "Blog Post", "License cc-by" and "Contest <key>". `/post/<unknown-slug>` returns 200.

**Decisions (binding):**
- The site name is `SEO.siteName` = "CLAOJ - Nền tảng Lập trình Thi đấu". The title template stays `%s | CLAOJ`.
- English is not served (`/en/*` 307s to vi), but `en.json` must get the same keys so lookups never miss.
- Client pages (`'use client'` page.tsx) get metadata from a sibling **server** `layout.tsx` that exports `generateMetadata` and returns `children`. If a folder already has a layout (`settings/layout.tsx` uses `sectionLayout([...])`), keep that export as the default and add `generateMetadata` next to it.
- Private and auth-only pages (settings, notifications, tickets, ticket/*, submission/[id], submissions/diff, post/new, post/[slug]/edit, organization/[id]/manage, the organization `*/new` pages, organizations/create, ticket/create) get a title only. They get no canonical or openGraph, because robots disallows most of them.

## Files

- `claoj-web/src/lib/seo.ts`: add `pageMetadata()` here. Do not create a new file.
- `claoj-web/src/i18n/vi.json`, `claoj-web/src/i18n/en.json` (`SEO` namespace)
- `claoj-web/src/app/[locale]/layout.tsx`: the default title
- `claoj-web/src/app/[locale]/**/page.tsx` or a new sibling `layout.tsx`, one per page below
- `claoj-web/src/lib/utils.ts`: only if a title helper is needed. Do not change `contestFormatLabel` itself; other UI uses it.

## Task 1: helper and test

Add to `lib/seo.ts`:

```ts
export async function pageMetadata(
  locale: string,
  key: string,                    // SEO namespace key, e.g. 'users'
  path?: string,                  // public path for canonical + og; omit for private pages
  values?: Record<string, string | number>,
): Promise<Metadata>
```

It reads `SEO.<key>.title` and the optional `SEO.<key>.description` with `getTranslations`. It returns `{ title, description, alternates: { canonical }, openGraph: { title, description, type: 'website', locale, url, siteName: 'CLAOJ' } }`. When `path` is missing it returns only `{ title }`. `openGraph.title` must equal `title`.

Test `src/lib/__tests__/seo.pageMetadata.test.ts`, mocking `next-intl/server` the way existing tests mock it (`git grep "next-intl/server" -- "*.test.*"`):
- The title comes from the key, and og.title equals the title.
- No path: only `title` is returned.

Commit: `feat(seo): pageMetadata helper for per-page titles`

## Task 2: one site name

- `app/[locale]/layout.tsx`: `title.default`, `openGraph.title` and `twitter.title` all become "CLAOJ - Nền tảng Lập trình Thi đấu". Descriptions stay as they are.
- `lib/seo.ts`: the default `title` fields (`git grep -n "Hệ thống chấm bài tự động CLAOJ'" lib/seo.ts`) become the same string. Descriptions and the og image `alt` stay.
- Leave `vi.json` text that is body copy (`description`, `subtitle`) alone.

Commit: `fix(seo): one site name in default titles`

## Task 3: titles for public pages

Add vi keys, and en equivalents, under `SEO` where they are missing. Reuse the existing keys `users`, `submissions`, `stats`, `organizations` and `blog`, whose pages never used them. Suggested vi titles:

| Route | Key | vi title |
|---|---|---|
| `/users` | users | (existing) Người dùng |
| `/organizations` | organizations | (existing) |
| `/organization/[id]` | organization | `{name}`, using the org name from the same public fetch the page already does (or a cached `fetchPublic`). Fallback "Tổ chức". |
| `/organization/[id]/blog` | organizationBlog | "Bài viết – {name}" or fallback "Bài viết tổ chức" |
| `/submissions` | submissions | (existing) |
| `/post` | blog | (existing) |
| `/stats` | stats | (existing) |
| `/contests/calendar` | contestsCalendar | Lịch kỳ thi |
| `/contributors` | contributors | Người đóng góp |
| `/login` | login | Đăng nhập |
| `/register` | register | Đăng ký |
| `/forgot-password` | forgotPassword | Quên mật khẩu |
| `/reset-password` | resetPassword | Đặt lại mật khẩu |
| `/verify-email`, `/resend-verification` | verifyEmail, resendVerification | Xác minh email, Gửi lại email xác minh |
| `/problem/[code]/editorial` | editorial | "Lời giải {code}" |
| `/problem/[code]/tickets` | problemTickets | "Báo lỗi {code}" |
| `/problems/suggest` (and `/new`) | problemSuggest | Đề xuất bài tập |
| `/problems/random` | problemsRandom | Bài tập ngẫu nhiên |
| `/runtimes`, `/runtimes/matrix` | runtimes | Trình biên dịch |
| `/status` | status | Trạng thái máy chấm |
| `/user/[username]/blog` | userBlog | "Bài viết của {username}" |
| `/contest/[key]/stats` | contestStats | "Thống kê – {name}" (fallback: key) |
| `/contest/[key]/rank/[problem]` | contestRank | "Xếp hạng {problem} – {name}" |
| `/contest/[key]/submissions/[user]` (and `/[problem]`) | contestUserSubmissions | "Bài nộp của {user} – {name}" |
| not-found | notFound | Không tìm thấy trang |

Public pages pass `path` so they get a canonical. Paths with user-specific segments still canonicalise to themselves. Dynamic titles reuse the page's existing cached fetch where one exists, and otherwise use the param as-is. Do not add a new backend call per page beyond one `fetchPublic` for the contest and organization names.

**Do not edit** `app/[locale]/contest/[key]/stats/page.tsx`: it has someone else's uncommitted change. Put the stats title in a new `contest/[key]/stats/layout.tsx`.

Commit: `feat(seo): Vietnamese titles for every public page`

## Task 4: titles for private pages

The title only (`pageMetadata(locale, key)` without a path) for the private pages listed under Decisions. Keys and vi text: settings "Cài đặt", notifications "Thông báo", tickets "Báo lỗi", ticket "Báo lỗi #{id}", submission "Bài nộp #{id}", submissionDiff "So sánh bài nộp", postNew "Viết bài", postEdit "Sửa bài viết", orgManage "Quản lý tổ chức", orgNewProblem "Tạo bài tập", orgNewContest "Tạo kỳ thi", orgNewPost "Viết bài", orgCreate "Tạo tổ chức", ticketCreate "Gửi báo lỗi". Admin pages are out of scope.

Commit: `feat(seo): titles for signed-in pages`

## Task 5: bad titles and fallbacks

- Contest title (`contest/[key]/page.tsx` `generateMetadata`): the title becomes `contest.name` only. The format stays in the description, which already has it. og.title equals the title.
- Not-found fallbacks: `Contest ${key}` becomes the vi `SEO.contest.title` + key. `post/[slug]` "Blog Post" is replaced: when the post is missing, call `notFound()` (follow the guest-404 pattern already in contest/problem: `git grep -n "notFoundForGuest"`) so `/post/<unknown>` returns 404. `license/[key]` uses vi "Giấy phép {key}". Each og.title equals its title.

Commit: `fix(seo): no DMOJ or English fallback titles; unknown post 404s`

## Task 6: check

`cd claoj-web && npx tsc --noEmit && npm run lint && npm test`. Then `npm run build` once, then `npx next start -p 3123` with `SITE_URL=https://claoj.edu.vn` and the API env the dev docs use (`docs/development.md`). If no backend is reachable, record that and check only the pages that render without data (login, register, calendar, not-found). Curl the `<title>` of each Task 3 route and confirm:
- none equals the bare site name, except `/`;
- every title ends in `| CLAOJ`, except `/`;
- og:title equals the title text before ` | CLAOJ`.

Record the curl table in the ledger. Stop the server.

## Review Focus

1. No page.tsx with `'use client'` exports metadata (Next ignores it there, or it is a build error).
2. og.title equals the title in every generateMetadata.
3. No new per-request backend calls except one `fetchPublic` for the contest and organization names, deduped with `cache()` where the page fetches the same thing.
4. The 12 pre-existing uncommitted files are untouched and unstaged.
5. vi.json and en.json have identical key sets under `SEO`.
6. `/post/<unknown>` returns 404, and real posts still render.

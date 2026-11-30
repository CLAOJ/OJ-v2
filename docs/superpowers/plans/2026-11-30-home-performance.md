# Homepage Performance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cut the homepage's mobile LCP, measured at 6.4s, by server-rendering the first blog page and the contest list. Stop off-screen post images from competing with it.

**Architecture:** `app/[locale]/page.tsx` fetches two things anonymously with the existing `fetchPublic`: the first page of `/blogs` and a single `/contests?page_size=100`. It passes them as `initial` to `HomePageContent`, which seeds React Query with `initialData` and still refetches on mount for signed-in viewers. Today ongoing and upcoming contests are two separate queries hitting the same URL; they become one query plus a pure split helper. Markdown images get `loading="lazy"` and `decoding="async"`.

**Tech Stack:** Next.js 16 app router, @tanstack/react-query, react-markdown; jest (jsdom, no testing-library).

**Spec:** PageSpeed mobile run on https://claoj.edu.vn/ (2026-11-30):
- Lab results: performance 56, LCP 6.4s, TBT 910ms, CLS 0.
- Script evaluation takes 2.3s; one chunk accounts for 2.1s of it (react-markdown + KaTeX for the post bodies).
- 1,863 DOM elements.
- Two post images from `i.postimg.cc` (391 KB and 277 KB) are shown at 308px wide, with no lazy loading.
- The homepage server HTML has no posts: `HomePageContent` is `'use client'` and starts 8 queries after hydration, two of them for the identical `/contests?page_size=100`.
- The server response itself is fast (207 ms).

## Global Constraints

- No new dependencies.
- Use `fetchPublic` from `@/lib/serverFetch`, and never let a fetch failure break the page. On error, render exactly what renders today: client fetch, no initial data.
- Keep the query keys `['blog-posts']`, because the vote mutation invalidates that key.
- Branch `seo/home-performance`; one commit per task, `perf(home): …`.

## Review Focus

- Backend down during SSR → the homepage still returns 200 and loads posts on the client exactly as before. Pinned in Task 2.
- A signed-in viewer still sees their own vote state after load, because the query refetches on mount over the anonymous SSR data. Pinned in Task 2 (no `staleTime` override on `['blog-posts']`).
- Infinite scroll still loads page 2 after SSR seeds page 1, so `pageParams` must be `[1]`. Pinned in Task 2.
- A contest that starts or ends while the page is open moves between "ongoing" and "upcoming" exactly as it does today, because the split uses `Date.now()` at render time. Pinned in Task 2.
- A Markdown image with an explicit `width` attribute (`<img width="500px">` from raw HTML) keeps its width. Pinned in Task 1.

---

### Task 1: Lazy Markdown images

**Files:**
- Create: `claoj-web/src/components/common/markdownImage.tsx`
- Modify: `claoj-web/src/components/common/Markdown.tsx` (`const components`, ~line 25)
- Test: `claoj-web/src/__tests__/components/markdownImage.test.tsx`

**Interfaces:**
- Produces: `export function MarkdownImage(props: React.ImgHTMLAttributes<HTMLImageElement> & { node?: unknown })`. It renders `<img>` with every prop except `node`, plus `loading="lazy"` and `decoding="async"`, unless the caller passes `loading` itself. Register it as `components.img`.

- [ ] **Step 1: Write failing test.** Use `renderToStaticMarkup` from `react-dom/server`:
  - `<MarkdownImage src="x.png" alt="a" />` → contains `loading="lazy"`, `decoding="async"`, `alt="a"`.
  - `<MarkdownImage src="x.png" width="500px" node={{}} />` → contains `width="500px"` and no `node=`.
  - `loading="eager"` → contains `loading="eager"`.
- [ ] **Step 2: Run** `cd claoj-web && npx jest src/__tests__/components/markdownImage.test.tsx` → FAIL.
- [ ] **Step 3: Implement**, and add `img: MarkdownImage` to `components`.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint` → PASS.
- [ ] **Step 5: Commit** `perf(home): lazy-load markdown images`

### Task 2: Server-seeded homepage posts and contests

**Files:**
- Create: `claoj-web/src/lib/homeContests.ts`
- Test: `claoj-web/src/__tests__/lib/homeContests.test.ts`
- Modify: `claoj-web/src/app/[locale]/page.tsx`
- Modify: `claoj-web/src/app/[locale]/HomePageContent.tsx` (the `useInfiniteQuery` for `['blog-posts']` and the two contest `useQuery`s, ~lines 64-112)

**Interfaces:**
- Produces:
  - `splitContests(contests: Contest[], now: number): { ongoing: Contest[]; upcoming: Contest[] }` in `lib/homeContests.ts`.
    - `ongoing` = `start <= now <= end`; `upcoming` = `start > now`.
    - Each list keeps the input order and is sliced to 5.
    - This matches today's filters exactly.
  - `export type HomeInitial = { posts: BlogPost[] | null; contests: Contest[] | null }`, exported from `HomePageContent.tsx`.
  - `HomePageContent({ initial }: { initial?: HomeInitial })`.
- Consumes: `fetchPublic` from `@/lib/serverFetch`.

**Server `page.tsx`:**
- `Promise.all` of `fetchPublic<{ data: BlogPost[] }>('/blogs?page_size=5&page=1')` and `fetchPublic<{ results: Contest[] }>('/contests?page_size=100')`.
- Pass `initial={{ posts: blogs.data?.data ?? null, contests: contests.data?.results ?? null }}`.

**`HomePageContent`:**
- `['blog-posts']` gets `initialData: initial?.posts ? { pages: [{ data: initial.posts, page: 1 }], pageParams: [1] } : undefined`.
- Replace the two contest queries with one `useQuery({ queryKey: ['home-contests'], queryFn: … /contests?page_size=100 → results, initialData: initial?.contests ?? undefined })`.
- Then `const { ongoing: ongoingContests, upcoming: upcomingContests } = splitContests(data ?? [], Date.now())`, keeping the existing variable names so the JSX is unchanged.
- Do not set `staleTime`.

- [ ] **Step 1: Write failing tests** for `splitContests`, with `now = Date.parse('2026-11-30T12:00:00Z')`:
  - running, future and past contests → `ongoing` = [running], `upcoming` = [future].
  - a contest whose start equals `now` counts as ongoing.
  - 7 future contests → `upcoming` has length 5, in input order.
  - `[]` → both empty.
- [ ] **Step 2: Run** `npx jest src/__tests__/lib/homeContests.test.ts` → FAIL.
- [ ] **Step 3: Implement** `splitContests`, the server fetch in `page.tsx`, and the `HomePageContent` changes.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint` → PASS.
- [ ] **Step 5: Verify against a production build.** Set `NEXT_PUBLIC_API_URL=https://claoj.edu.vn/api` and `SITE_URL=https://claoj.edu.vn` for both build and start. Run `npm run build`, then `PORT=3100 npm start` in the background.
  - The server HTML contains the newest post's title. Get it with `curl -s https://claoj.edu.vn/api/blogs?page_size=1`, then `grep` for it in `curl -s localhost:3100/`.
  - With `NEXT_PUBLIC_API_URL=http://127.0.0.1:9` (a dead port), rebuild and start again: `curl -s -o /dev/null -w '%{http_code}' localhost:3100/` → `200`.

  Stop the server afterwards. If the production API is unreachable from the machine, record `Ruling: SSR curl not run — <error>` and continue.
- [ ] **Step 6: Commit** `perf(home): server-render the first blog page and contests`

---

## Out of scope

- Shipping less markdown/KaTeX JS (server-only markdown for post bodies). This is the remaining TBT cost and needs a server/client component split of `Markdown`. Measure again after this plan first.
- Cloudflare browser-cache TTL for `/static/*`, currently 4 hours. It's a dashboard setting.
- Image re-hosting or resizing of post images on postimg/iili.
